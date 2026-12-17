import json


def extract_object(text: str) -> dict | None:
    """Accept an object wrapped in a Markdown fence or explanatory prose."""
    start, end = text.find("{"), text.rfind("}")
    if start < 0 or end <= start:
        return None
    try:
        return json.loads(text[start:end + 1])
    except (ValueError, RecursionError):
        return None
