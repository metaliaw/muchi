"""CLI entrypoint for MUCHI black-box QA suites."""

import argparse
import os
import sys

import fuzz_check
from http_client import Suite, load_config
import owasp_check
import spec_check


def main():
    parser = argparse.ArgumentParser(description="Run MUCHI black-box QA suites against MUCHI_API_URL.")
    parser.add_argument("suite", nargs="?", default="all", choices=["spec", "fuzz", "owasp", "all"])
    parser.add_argument("--seed", type=int, default=int(os.environ.get("MUCHI_QA_SEED", "20261217")))
    args = parser.parse_args()

    base, token, admin_token = load_config()
    print(f"Target API: {base}")

    rc = 0
    if args.suite in {"spec", "all"}:
        rc |= spec_check.run(Suite(base, token, admin_token))
    if args.suite in {"fuzz", "all"}:
        rc |= fuzz_check.run(Suite(base, token, admin_token), seed=args.seed)
    if args.suite in {"owasp", "all"}:
        rc |= owasp_check.run(Suite(base, token, admin_token))
    sys.exit(rc)


if __name__ == "__main__":
    main()
