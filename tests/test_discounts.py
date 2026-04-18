import unittest

from discounts import calculate_discounted_total


class DiscountTests(unittest.TestCase):
    def test_regular_customer_without_discount(self):
        self.assertEqual(calculate_discounted_total(10.0, 2), 20.0)

    def test_bulk_discount_is_applied(self):
        self.assertEqual(calculate_discounted_total(10.0, 10), 90.0)

    def test_vip_bulk_discount_stacks(self):
        self.assertEqual(calculate_discounted_total(10.0, 10, is_vip=True), 85.5)

    def test_empty_order_costs_nothing(self):
        self.assertEqual(calculate_discounted_total(10.0, 0), 0.0)


if __name__ == "__main__":
    unittest.main()
