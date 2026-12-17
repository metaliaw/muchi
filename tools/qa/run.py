"""CLI entrypoint for MUCHI black-box QA suites."""

import argparse
import os
import sys

import bff_check
import fuzz_check
from http_client import Suite, load_config
import owasp_check
import spec_check


def main():
    parser = argparse.ArgumentParser(description="Run MUCHI black-box QA suites against MUCHI_API_URL / MUCHI_BFF_URL.")
    parser.add_argument("suite", nargs="?", default="all", choices=["spec", "fuzz", "owasp", "bff", "all"])
    parser.add_argument("--seed", type=int, default=int(os.environ.get("MUCHI_QA_SEED", "20261217")))
    args = parser.parse_args()

    need_api_token = args.suite in {"spec", "fuzz", "owasp", "all"}
    base, bff_base, token, admin_token = load_config(require_token=need_api_token)
    rc = 0
    if args.suite in {"spec", "fuzz", "owasp", "all"}:
        print(f"Target API: {base}")
    if args.suite in {"spec", "all"}:
        rc |= spec_check.run(Suite(base, token, admin_token))
    if args.suite in {"fuzz", "all"}:
        rc |= fuzz_check.run(Suite(base, token, admin_token), seed=args.seed)
    if args.suite in {"owasp", "all"}:
        rc |= owasp_check.run(Suite(base, token, admin_token))
    if args.suite == "bff":
        print(f"Target BFF: {bff_base}")
        rc |= bff_check.run(Suite(bff_base, ""))
    elif args.suite == "all" and os.environ.get("MUCHI_BFF_URL"):
        print(f"Target BFF: {bff_base}")
        rc |= bff_check.run(Suite(bff_base, ""))
    sys.exit(rc)


if __name__ == "__main__":
    main()
