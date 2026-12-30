# SPDX-License-Identifier: GPL-2.0-only

"""Table test for the CI coverage gate."""

from coverage_gate import check_gate

# measured, base_baseline, tolerance, pr_baseline, want_ok, want_noise
CASES = [
    (74.8, 75.1, 0.2, 75.1, False, False),
    (74.9, 75.1, 0.2, 75.1, True, True),
    (75.0, 75.1, 0.2, 75.1, True, True),
    (75.1, 75.1, 0.2, 75.1, True, False),
    (75.3, 75.1, 0.2, 75.1, True, False),
    (75.4, 75.1, 0.2, 75.1, False, False),
    (77.4, 75.1, 0.2, 77.5, True, False),
    (77.5, 75.1, 0.2, 77.5, True, False),
    (77.6, 75.1, 0.2, 77.5, True, False),
    (77.8, 75.1, 0.2, 77.5, False, False),
    (77.5, 75.1, 0.2, 75.1, False, False),
    (77.5, 75.1, 0.2, None, False, False),
]


def main():
    failed = 0
    for measured, base, tol, pr, want_ok, want_noise in CASES:
        ok, noise, message = check_gate(measured, base, tol, pr)
        if ok != want_ok or noise != want_noise:
            failed += 1
            print(
                f"FAIL measured={measured} base={base} pr={pr}: "
                f"ok={ok} noise={noise} want ok={want_ok} noise={want_noise} {message}"
            )
    if failed:
        raise SystemExit(f"{failed} coverage gate cases failed")
    print(f"{len(CASES)} coverage gate cases passed")


if __name__ == "__main__":
    main()
