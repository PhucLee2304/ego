"""Import the three THPT CSV files without resetting existing exams.

Usage: python scripts/import_thpt_csv.py SOURCE_DIR [--apply]
The default run validates and previews; --apply writes one PostgreSQL transaction.
"""

import argparse
import csv
import re
import subprocess
from collections import defaultdict
from pathlib import Path


SOURCE_GROUPS = (
    ("tests.csv", "questions.csv", "answers.csv"),
    ("tests2and3.csv", "questions2and3.csv", "answers2and3.csv"),
)


def read_csv(path: Path, columns: set[str]) -> list[dict[str, str]]:
    with path.open(encoding="utf-8-sig", newline="") as handle:
        reader = csv.DictReader(handle)
        if reader.fieldnames is None or not columns.issubset(reader.fieldnames):
            raise ValueError(f"{path.name}: expected columns {sorted(columns)}")
        return list(reader)


def load_exams(source: Path) -> list[tuple[dict, list[tuple[dict, list[dict]]]]]:
    exams = []
    titles = set()
    for tests_file, questions_file, answers_file in SOURCE_GROUPS:
        tests = read_csv(source / tests_file, {"id", "title", "total_questions"})
        questions = read_csv(
            source / questions_file,
            {"id", "test_id", "question_number", "content", "correct_answer"},
        )
        answers = read_csv(
            source / answers_file,
            {"id", "question_id", "answer_value", "answer_text"},
        )
        by_test = defaultdict(list)
        by_question = defaultdict(list)
        for question in questions:
            by_test[question["test_id"]].append(question)
        for answer in answers:
            by_question[answer["question_id"]].append(answer)
        if len({row["id"] for row in tests}) != len(tests):
            raise ValueError(f"{tests_file}: duplicate test ID")
        if len({row["id"] for row in questions}) != len(questions):
            raise ValueError(f"{questions_file}: duplicate question ID")
        if len({row["id"] for row in answers}) != len(answers):
            raise ValueError(f"{answers_file}: duplicate answer ID")
        if set(by_test) != {row["id"] for row in tests}:
            raise ValueError(f"{questions_file}: unknown or missing test ID")
        if set(by_question) != {row["id"] for row in questions}:
            raise ValueError(f"{answers_file}: unknown or missing question ID")
        for test in tests:
            title = test["title"].strip()
            if not title or title in titles:
                raise ValueError(f"duplicate or empty test title: {title!r}")
            titles.add(title)
            rows = sorted(by_test[test["id"]], key=lambda q: int(q["question_number"]))
            if len(rows) != int(test["total_questions"]):
                raise ValueError(f"{title}: expected {test['total_questions']} questions, got {len(rows)}")
            if [int(q["question_number"]) for q in rows] != list(range(1, len(rows) + 1)):
                raise ValueError(f"{title}: question numbers must be consecutive")
            mapped = []
            for question in rows:
                if not question["content"].strip():
                    raise ValueError(f"{title}: empty question {question['id']}")
                options = sorted(by_question[question["id"]], key=lambda a: a["answer_value"])
                if [a["answer_value"].upper() for a in options] != ["A", "B", "C", "D"]:
                    raise ValueError(f"{title}: question {question['id']} needs A-D options")
                if question["correct_answer"].upper() not in {a["answer_value"].upper() for a in options}:
                    raise ValueError(f"{title}: question {question['id']} has no correct option")
                if any(not a["answer_text"].strip() for a in options):
                    raise ValueError(f"{title}: question {question['id']} has an empty option")
                mapped.append((question, options))
            exams.append((test, mapped))
    return exams


def literal(value: str) -> str:
    if "\x00" in value:
        raise ValueError("NUL byte in CSV")
    return "'" + value.replace("'", "''") + "'"


def build_sql(exams: list[tuple[dict, list[tuple[dict, list[dict]]]]]) -> str:
    sql = ["SET client_encoding = 'UTF8';"]
    for test, questions in exams:
        title = test["title"].strip()
        title_sql = literal(title)
        year = re.search(r"(?:19|20)\d{2}", title)
        year_sql = year.group() if year else "NULL"
        sql.append(
            "DO $$ BEGIN IF EXISTS (SELECT 1 FROM exams WHERE type = 'THPT' "
            f"AND title = {title_sql} AND deleted_at IS NULL) THEN "
            f"RAISE EXCEPTION 'THPT exam already exists'; END IF; END $$;"
        )
        sql.append(
            "INSERT INTO exams (created_at, updated_at, title, is_public, type, year) "
            f"VALUES (NOW(), NOW(), {title_sql}, TRUE, 'THPT', {year_sql});"
        )
        sql.append(
            "INSERT INTO sections (created_at, updated_at, code, title, \"order\", duration, exam_id) "
            "VALUES (NOW(), NOW(), 'FULL', 'Full', 1, 60, currval('exams_id_seq'));"
        )
        for question, options in questions:
            number = int(question["question_number"])
            sql.append(
                "INSERT INTO questions (created_at, updated_at, content, explanation, \"order\", "
                "number, excluded_from_score, section_id) VALUES "
                f"(NOW(), NOW(), {literal(question['content'].strip())}, '', {number}, {number}, "
                "FALSE, currval('sections_id_seq'));"
            )
            for index, option in enumerate(options, 1):
                key = option["answer_value"].upper()
                correct = "TRUE" if key == question["correct_answer"].upper() else "FALSE"
                sql.append(
                    "INSERT INTO options (created_at, updated_at, key, content, is_correct, \"order\", question_id) "
                    f"VALUES (NOW(), NOW(), '{key}', {literal(option['answer_text'].strip())}, "
                    f"{correct}, {index}, currval('questions_id_seq'));"
                )
    return "\n".join(sql) + "\n"


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("--container", default="ego-learning-db")
    parser.add_argument("--database", default="learningdb")
    parser.add_argument("--apply", action="store_true")
    args = parser.parse_args()
    exams = load_exams(args.source)
    print(f"Validated {len(exams)} THPT exams, {sum(len(q) for _, q in exams)} questions, "
          f"{sum(len(options) for _, q in exams for _, options in q)} options.")
    for test, _ in exams:
        print(f"  {ascii(test['title'])}")
    if not args.apply:
        print("Preview only. Pass --apply to import into the local learning database.")
        return
    command = ["docker", "exec", "-i", args.container, "psql", "-X", "-q", "-v", "ON_ERROR_STOP=1",
               "-1", "-U", "postgres", "-d", args.database, "-f", "-"]
    subprocess.run(command, input=build_sql(exams), text=True, encoding="utf-8", check=True)
    print("Import committed.")


if __name__ == "__main__":
    main()
