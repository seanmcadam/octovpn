# SPDX-License-Identifier: GPL-2.0-only

"""Coverage gate used by CI.

A pull request fails when measured coverage falls more than
tolerance_pct below the base-branch baseline. A rise of more than
tolerance_pct requires the pull request baseline to be raised above
the base baseline and to stay within tolerance_pct of the measured
value. The raised baseline does not have to equal the measurement.
"""


def round1(value):
    return float(f"{value:.1f}")


def check_gate(measured, base_baseline, tolerance_pct, pr_baseline):
    """Return (ok, noise, message).

    noise is true when measured dips below the base baseline but stays
    inside the tolerance band.
    """
    measured = round1(measured)
    base_baseline = round1(base_baseline)
    tolerance_pct = float(tolerance_pct)
    floor = round1(base_baseline - tolerance_pct)
    ceil = round1(base_baseline + tolerance_pct)
    noise = floor <= measured < base_baseline

    if measured < floor:
        return False, False, (
            f"coverage {measured:.1f}% is below baseline {base_baseline:.1f}% "
            f"minus tolerance {tolerance_pct:.1f}"
        )

    if measured > ceil:
        if pr_baseline is None:
            return False, False, "coverage-baseline.json must set total_percent"
        pr_baseline = round1(pr_baseline)
        if pr_baseline <= base_baseline:
            return False, False, (
                f"coverage rose to {measured:.1f}%; "
                f"raise coverage-baseline.json above {base_baseline:.1f}"
            )
        if abs(measured - pr_baseline) > tolerance_pct + 1e-9:
            return False, False, (
                f"coverage {measured:.1f}% is more than {tolerance_pct:.1f} "
                f"from pull request baseline {pr_baseline:.1f}%"
            )

    return True, noise, ""
