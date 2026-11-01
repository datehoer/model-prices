"""Guard catalog data boundaries; monetary execution uses the real Go engine."""
import json
import math
import unittest
from datetime import date, datetime
from decimal import Decimal
from pathlib import Path
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parent.parent


class CatalogIntegrity(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.sources = json.loads((ROOT / 'sources.json').read_text())
        cls.references = json.loads((ROOT / 'price-references.json').read_text())['models']
        cls.cases = json.loads((ROOT / 'scripts/pricing_cases.json').read_text())
        cls.active = set(cls.sources['models']) | set(cls.sources['contracts'])

    def check_reference_url(self, value):
        url = urlsplit(value)
        self.assertEqual(url.scheme, 'https')
        self.assertTrue(url.hostname)
        self.assertIsNone(url.username)
        self.assertIsNone(url.password)

    def test_reference_only_tariffs_cannot_overlap_active_prices(self):
        self.assertTrue(self.references)
        self.assertFalse(self.active & self.references.keys())
        for model, record in self.references.items():
            with self.subTest(model=model):
                self.assertIs(record['eligible_for_binding'], False)
                self.assertNotIn('expression', record)
                self.assertTrue(record['reason'].strip())
                self.check_reference_url(record['source_url'])
                date.fromisoformat(record['verified_at'])

    def test_reference_rates_are_explicit_finite_decimal_amounts(self):
        def check(rates):
            for key, value in rates.items():
                if isinstance(value, dict):
                    check(value)
                elif key not in {'currency', 'region'}:
                    self.assertIsInstance(value, str)
                    amount = Decimal(value)
                    self.assertTrue(amount.is_finite())
                    self.assertGreaterEqual(amount, 0)
        for model, record in self.references.items():
            with self.subTest(model=model):
                self.assertIn(record['rates']['currency'], {'USD', 'CNY'})
                check(record['rates'])

    def test_verified_manual_contracts_retain_evidence(self):
        for model, contract in self.sources['contracts'].items():
            if 'verified_at' not in contract:
                continue
            with self.subTest(model=model):
                date.fromisoformat(contract['verified_at'])
                self.assertTrue(contract['source_model'].strip())
                self.check_reference_url(contract['source_url'])
                for url in contract.get('evidence_urls', []):
                    self.check_reference_url(url)

    def test_monetary_examples_use_known_models_and_dimensions(self):
        fields = {'P', 'C', 'Len', 'CR', 'CC', 'CC1h', 'CC12h', 'Img',
                  'ImgCR', 'ImgO', 'AI', 'AICR', 'AO', 'AudioSeconds',
                  'OCRPages', 'TextChars'}
        names = set()
        self.assertTrue(self.cases)
        for example in self.cases:
            with self.subTest(name=example['name']):
                self.assertNotIn(example['name'], names)
                names.add(example['name'])
                self.assertIn(example['model'], self.active)
                self.assertTrue(math.isfinite(example['expected_usd']))
                self.assertGreaterEqual(example['expected_usd'], 0)
                self.assertFalse(set(example['tokens']) - fields)
                for value in example['tokens'].values():
                    self.assertTrue(math.isfinite(value))
                    self.assertGreaterEqual(value, 0)
                if 'now' in example:
                    self.assertIsNotNone(datetime.fromisoformat(example['now']).tzinfo)


if __name__ == '__main__':
    unittest.main()
