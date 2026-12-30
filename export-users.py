#!/usr/bin/env python3
import argparse
import csv
import sqlite3
import sys
from pathlib import Path

parser = argparse.ArgumentParser(description="Export all stored profiles as CSV to stdout.")
parser.add_argument("database", nargs="?", type=Path,
                    default=Path(__file__).resolve().with_name("world.sqlite"))
args = parser.parse_args()

with sqlite3.connect(args.database.resolve().as_uri() + "?mode=ro", uri=True) as db:
    cursor = db.execute("""
        SELECT a.id, a.handle, a.name, a.location, a.bio, a.protected,
               c.country_qid, c.status AS country_lookup_status
        FROM accounts a
        LEFT JOIN location_countries c ON c.location = CASE WHEN trim(a.location) COLLATE BINARY = 'Caba'
                               THEN 'Caba' ELSE lower(trim(a.location)) END
        ORDER BY a.handle, a.id
    """)
    writer = csv.writer(sys.stdout)
    writer.writerow([field[0] for field in cursor.description])
    writer.writerows(cursor)
