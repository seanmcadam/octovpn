# SPDX-License-Identifier: GPL-2.0-only

"""Bootstrap for the protocol conformance harness.

The draft.22 reusable workflow checks out the caller repository and runs
`python3 -m conformance`. This package fetches octovpn-protocol at the
pinned tag and runs that harness.
"""
