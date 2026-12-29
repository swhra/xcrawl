#!/usr/bin/env python3
import argparse
import csv
import sqlite3
import sys
from datetime import datetime, timedelta, timezone
from email.utils import parsedate_to_datetime
from pathlib import Path

parser = argparse.ArgumentParser(description="Export tweets as CSV to stdout.")
parser.add_argument("database", nargs="?", type=Path,
                    default=Path(__file__).resolve().with_name("world.sqlite"))
args = parser.parse_args()


def utc_timestamp(value):
    if not value:
        return ""
    if value.isdecimal():
        stamp = datetime(1970, 1, 1, tzinfo=timezone.utc) + timedelta(milliseconds=int(value))
    else:
        try:
            stamp = datetime.fromisoformat(value.replace("Z", "+00:00"))
        except ValueError:
            stamp = parsedate_to_datetime(value)
        if stamp.tzinfo is None:
            raise ValueError("timestamp has no time zone")
    return stamp.astimezone(timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")


with sqlite3.connect(args.database.resolve().as_uri() + "?mode=ro", uri=True) as db:
    cursor = db.execute("""
        SELECT t.id, t.author_id, a.handle AS author_handle,
               a.location AS author_location, a.bio AS author_bio,
               t.created_at, t.text, t.lang, t.conversation_id,
               t.parent_id, t.parent_author_id, t.parent_handle
        FROM tweets t LEFT JOIN accounts a ON a.id = t.author_id
        ORDER BY length(t.id) DESC, t.id DESC
    """)
    writer = csv.writer(sys.stdout)
    writer.writerow([field[0] for field in cursor.description])
    for row in cursor:
        try:
            created_at = utc_timestamp(row[5])
        except (ValueError, OverflowError) as error:
            sys.exit(f"Tweet {row[0]}: {error}")
        writer.writerow((*row[:5], created_at, *row[6:]))
