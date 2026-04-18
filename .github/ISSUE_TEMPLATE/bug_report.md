---
name: Bug report
about: Report a reproducible defect in the dummy repository
title: "[Bug] Discount calculation fails for VIP bulk orders"
labels: bug
assignees: ""
---

## Summary

`calculate_discounted_total` returns the wrong value when a customer is both VIP and eligible for the bulk discount.

## Steps to reproduce

1. Run `python3 -m unittest discover -s tests -v`
2. Observe the failing tests in `tests/test_discounts.py`

## Expected result

- VIP customers should receive the extra discount on top of the bulk discount.
- Orders with quantity `0` should return `0.0`

## Actual result

- VIP bulk orders return `90.0` instead of `85.5`
- Empty orders return `4.99` instead of `0.0`

## Notes

This repository is intentionally broken for issue-triage testing.
