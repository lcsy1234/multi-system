"""Initialize the local inspection table from the existing raw XLSX export."""
import datetime
import os
import re
import sqlite3
import sys
import tempfile
import zipfile
from pathlib import Path
from xml.parsers import expat


def initialize(source, destination):
    destination.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=destination.parent) as temporary:
        db = sqlite3.connect(temporary.name)
        db.execute("CREATE TABLE fields (key TEXT PRIMARY KEY, label TEXT NOT NULL)")
        keys, dates = [], []
        row = {}
        column = 0
        reading = False
        insert = ""

        def start(tag, attrs):
            nonlocal column, reading
            if tag == "c":
                if attrs.get("t") == "s":
                    raise ValueError("Expected raw inline-string export")
                column = 0
                for letter in re.match(r"[A-Z]+", attrs["r"])[0]:
                    column = column * 26 + ord(letter) - 64
                row[column] = ""
            if tag in ("v", "t"):
                reading = True

        def characters(text):
            if reading:
                row[column] += text

        def end(tag):
            nonlocal reading, insert
            if tag in ("v", "t"):
                reading = False
            if tag != "row" or not row:
                return
            if not keys:
                for index in range(1, max(row) + 1):
                    match = re.fullmatch(r"([a-z][a-z0-9_]*)(?:\s+\((.*)\))?", row[index], re.S)
                    key, label = match.groups()
                    keys.append(key)
                    if key.endswith("_time") or key.endswith("_at") or key == "stat_date":
                        dates.append(index)
                    db.execute("INSERT INTO fields VALUES (?,?)", (key, label or key))
                if not {"task_code", "task_name", "first_exec_time"} <= set(keys):
                    raise ValueError("Missing inspection fields")
                columns = [f'"{key}" TEXT' for key in keys]
                db.execute("CREATE TABLE ads_inspection_task_detail (" + ",".join(columns) + ", PRIMARY KEY(task_code))")
                insert = "INSERT INTO ads_inspection_task_detail VALUES (" + ",".join("?" for key in keys) + ")"
            elif any(row.values()):
                for index in dates:
                    raw = row.get(index, "")
                    if re.fullmatch(r"\d+(?:\.\d+)?", raw) and 1 <= float(raw) < 2958466:
                        day = datetime.datetime(1899, 12, 30) + datetime.timedelta(seconds=round(float(raw)*86400))
                        row[index] = day.isoformat(sep=" ")[:10 if keys[index-1] == "stat_date" else 19]
                if not row.get(keys.index("task_code")+1):
                    raise ValueError("Missing task code")
                db.execute(insert, [row.get(index, "") for index in range(1, len(keys)+1)])
            row.clear()

        parser = expat.ParserCreate()
        parser.StartElementHandler, parser.EndElementHandler, parser.CharacterDataHandler = start, end, characters
        try:
            with zipfile.ZipFile(source) as book, book.open("xl/worksheets/sheet1.xml") as sheet:
                parser.ParseFile(sheet)
            db.execute("CREATE INDEX inspection_execution ON ads_inspection_task_detail(first_exec_time)")
            db.commit()
        finally:
            db.close()
        os.link(temporary.name, destination)


if __name__ == "__main__":
    initialize(sys.argv[1], Path(sys.argv[2]))
