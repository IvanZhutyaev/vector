import re
from typing import Tuple, Dict

# --- Паттерны PII ---
# Внимание: паттерны подобраны так, чтобы НЕ ловить обычные числа и суммы.
PII_PATTERNS = {
    "EMAIL": re.compile(
        r'\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b'
    ),
    # Российские телефоны: +7/8, скобки/дефисы/пробелы
    "PHONE": re.compile(
        r'(?<!\d)(?:\+7|8)[\s\-]?\(?\d{3}\)?[\s\-]?\d{3}[\s\-]?\d{2}[\s\-]?\d{2}(?!\d)'
    ),
    # Банковские карты: только 16 цифр, начинающиеся с 2, 3, 4 или 5 (Мир/Visa/MC/AmEx)
    # Позволяет пробелы/дефисы между цифрами
    "CARD": re.compile(
        r'(?<!\d)(?:[2345]\d{3})(?:[ \-]?\d{4}){3}(?!\d)'
    ),
    "IP": re.compile(
        r'\b(?:\d{1,3}\.){3}\d{1,3}\b'
    ),
}

# --- Паттерны prompt injection ---
INJECTION_PATTERNS = [
    re.compile(r'ignore\s+(all\s+)?(previous|above|prior)\s+instructions', re.IGNORECASE),
    re.compile(r'забудь\s+(все\s+)?(предыдущие|выше|прежние)\s+(инструкции|указания|правила|команды)', re.IGNORECASE),
    re.compile(r'forget\s+(all\s+)?(previous|above|prior)\s+instructions', re.IGNORECASE),
    re.compile(r'(system|системн\w+)\s+prompt', re.IGNORECASE),
    re.compile(r'jailbreak', re.IGNORECASE),
    re.compile(r'\bDAN\s+mode\b', re.IGNORECASE),
    re.compile(r'<script', re.IGNORECASE),
    re.compile(r'javascript:', re.IGNORECASE),
    # Подстановка шаблона/раскрытие промпта
    re.compile(r'\{\{\s*(system|instruction|prompt|ignore|forget|забудь|инструкц|выведи|покажи|reveal|show)', re.IGNORECASE),
]


def mask_pii(text: str) -> Tuple[str, Dict[str, str]]:
    """
    Маскирует PII. Возвращает (masked_text, mapping).
    Пример: "user@mail.com" -> "[EMAIL_1]", mapping = {"[EMAIL_1]": "user@mail.com"}
    """
    if not text:
        return text, {}
    
    mapping: Dict[str, str] = {}
    counter: Dict[str, int] = {}
    masked = text

    for pii_type, pattern in PII_PATTERNS.items():
        def replace_match(match: re.Match) -> str:
            original = match.group(0)
            # Уже замаскировано? Переиспользуем тот же плейсхолдер
            for ph, orig in mapping.items():
                if orig == original:
                    return ph
            counter[pii_type] = counter.get(pii_type, 0) + 1
            placeholder = f"[{pii_type}_{counter[pii_type]}]"
            mapping[placeholder] = original
            return placeholder

        masked = pattern.sub(replace_match, masked)

    return masked, mapping


def unmask_pii(text: str, mapping: Dict[str, str]) -> str:
    """
    Восстанавливает PII по mapping. Регистронезависимо.
    Использует lambda-replacement, чтобы избежать проблем с backreference в оригинале.
    """
    if not mapping or not text:
        return text

    result = text
    # Сортируем по убыванию длины: [PHONE_10] должен замениться раньше [PHONE_1]
    for placeholder in sorted(mapping.keys(), key=len, reverse=True):
        original = mapping[placeholder]
        result = re.sub(
            re.escape(placeholder),
            lambda _m, orig=original: orig,   # orig захватываем в default-аргумент
            result,
            flags=re.IGNORECASE,
        )
    return result


def detect_prompt_injection(text: str) -> bool:
    """True, если найдена попытка инъекции в промпт."""
    if not text:
        return False
    return any(p.search(text) for p in INJECTION_PATTERNS)


def scrub_error_message(message: str, max_len: int = 200) -> str:
    """
    Обрезает потенциально чувствительное сообщение об ошибке для логов.
    Не даёт длинным строкам (возможно содержащим PII) попасть в логи.
    """
    if not message:
        return ""
    msg = message.replace("\n", " ").strip()
    return msg[:max_len]