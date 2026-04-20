#!/usr/bin/env python3
"""Flowra python node: read text on stdin, emit structured JSON on stdout.

Flowra passes the step's `input` as a JSON value on stdin. Here that's the raw
order string; we parse out line items and totals and print JSON, which the next
(LLM) step consumes. Real pipelines would do heavier ETL here (pandas, regex,
PDF parsing, etc.).
"""
import json
import re
import sys


def main() -> None:
    raw = json.load(sys.stdin)  # the rendered `input` string
    if not isinstance(raw, str):
        raw = json.dumps(raw)

    items = []
    # Matches e.g. "3x Widget ($12.50)" or "1x Gadget ($40)".
    for qty, name, price in re.findall(r"(\d+)x\s+([A-Za-z ]+?)\s*\(\$([\d.]+)\)", raw):
        items.append({"qty": int(qty), "name": name.strip(), "unit_price": float(price)})

    order_no = None
    if m := re.search(r"#(\d+)", raw):
        order_no = m.group(1)

    customer = None
    if m := re.search(r"Customer:\s*(.+?)\.?$", raw):
        customer = m.group(1).strip()

    total = round(sum(i["qty"] * i["unit_price"] for i in items), 2)

    json.dump(
        {"order_no": order_no, "customer": customer, "items": items, "total": total},
        sys.stdout,
        indent=2,
    )


if __name__ == "__main__":
    main()
