# Test

Dummy public repository for testing issue workflows.

## Reproducing the bug

Run:

```bash
python3 -m unittest discover -s tests -v
```

Expected problems:

- VIP customers should receive an extra 5% discount on top of quantity discounts.
- Orders with quantity `0` should return `0.0` instead of charging a shipping fee.

The current implementation fails both cases on purpose so a real bug report can be created.
