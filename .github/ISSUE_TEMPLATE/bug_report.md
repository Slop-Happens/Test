---
name: Bug report
about: Report a reproducible defect in the demo Go repository
title: "[Bug] Division by zero panic in MustDivide"
labels: bug
assignees: ""
---

## Summary

`MustDivide` panics when the divisor is `0`.

## Steps to reproduce

1. Run `go run .`
2. Observe the panic after the program processes the zero input

## Expected result

- The application should handle invalid divisors safely.
- A zero divisor should not crash the process.

## Actual result

- The process panics with `runtime error: integer divide by zero`.

## Notes

This repository intentionally contains a small bug so it can be used as a Varsynth demo target.
