"""Offline smoke test, timed walkthrough and optional Playwright screen recording."""
import argparse
from pathlib import Path
import tempfile
from time import monotonic
from zipfile import ZipFile

from playwright.sync_api import sync_playwright

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--minutes", type=int, choices=[3, 5], help="Omit for a quick check")
parser.add_argument("--record", type=Path, help="Destination WebM")
parser.add_argument("--shots", type=Path, help="Directory for PNG captures")
args = parser.parse_args()
archive = Path(__file__).resolve().parents[2] / "frontend/dist/Vector-offline.zip"
viewport = {"width": 1366, "height": 768}
with tempfile.TemporaryDirectory() as tmp, sync_playwright() as pw:
    with ZipFile(archive) as source:
        entry = Path(source.extract("Vector.html", tmp))
    browser = pw.chromium.launch()
    options = dict(record_video_dir=tmp, record_video_size=viewport) if args.record else {}
    ctx = browser.new_context(offline=True, viewport=viewport, reduced_motion="reduce", **options)
    errors = []
    ctx.on("request", lambda r: errors.append(r.url) if r.url.startswith(("http:", "https:")) else None)
    page = ctx.new_page()
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("console", lambda m: errors.append(m.text[:250]) if m.type == "error" else None)
    page.set_default_timeout(4000)
    page.goto(entry.as_uri())
    start = monotonic()

    def hold(second, name, focus=""):
        if focus:
            page.locator(focus).first.evaluate("(e) => e.scrollIntoView({block:'center',behavior:'instant'})")
        page.wait_for_timeout(240)
        assert not errors, errors[:4]
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        print(name, round(monotonic() - start, 1), flush=True)
        if args.shots:
            args.shots.mkdir(exist_ok=True, parents=True)
            page.screenshot(path=args.shots / f"{name}.png")
        if args.minutes:
            deadline = start + second * args.minutes / 3
            page.wait_for_timeout(max(0, deadline - monotonic()) * 1000)

    def click(name, role="button"):
        page.get_by_role(role, name=name, exact=True).click()

    def check(selector, value):
        page.locator(selector).first.wait_for()
        actual = page.locator(selector).first.inner_text()
        assert value in "".join(actual.split()), actual

    check(".summary-strip", "180ч")
    hold(14, "map")
    click("Схема процесса", "link")
    check(".strip", "100ч")
    click("Режим показа")
    hold(29, "flow")
    click("Исходные замеры")
    check("dialog[open]", "Замер2")
    hold(42, "evidence")
    page.keyboard.press("Escape")
    click("Завершить показ")
    click("Изменить этап")
    page.locator("fieldset input[type=number]").last.fill("2")
    hold(50, "edit", "fieldset")
    click("Сохранить")
    check(".strip", "80ч")
    click("Режим показа")
    hold(62, "changed")
    click("Завершить показ")
    click("Сбросить параметры")
    check(".strip", "100ч")
    click("Расчёт и ТЗ", "link")
    hold(76, "estimate")
    if not args.minutes:
        click("Посмотреть план")
        click("Сформировать ТЗ")
        with page.expect_download() as download:
            click("Скачать ТЗ · MD")
        assert "100 ч" in download.value.path().read_text()
    click("Пилот", "link")
    hold(84, "pilot")
    click("Смоделировать пилот")
    page.locator("#elapsed").fill("3")
    page.locator("#mistakes").fill("5")
    check(".pilot-panel[aria-live]", "Нужнадоработка")
    hold(97, "failed", ".sample")
    page.locator("#mistakes").fill("2")
    check(".pilot-panel[aria-live]", "Цельдостигнута")
    hold(111, "passed", ".sample")
    click("Вернуться на карту", "link")
    click("Пример подбора портфеля", "link")
    check(".numbers strong", "239899")
    if not args.minutes:
        with page.expect_download() as download:
            click("CSV")
        assert "239899" in download.value.path().read_text()
    hold(127, "finance")
    budget = page.get_by_label("Бюджет внедрения, ₽")
    budget.fill("180000")
    click("Подобрать портфель")
    check(".numbers strong", "165156")
    hold(141, "budget")
    budget.fill("250000")
    click("Подобрать портфель")
    check(".numbers strong", "239899")
    hold(150, "chart", ".numbers")
    click("Показать план и факт")
    check(".ledger .metrics", "-22000")
    hold(169, "ledger", ".ledger .metrics")
    page.evaluate("window.scrollTo({top:0, behavior:'instant'})")
    hold(175, "plan")
    with page.expect_navigation(wait_until="load"):
        click("Сбросить демо")
    check(".summary-strip", "180ч")
    hold(180, "reset")
    if not args.minutes:
        click("Пример подбора портфеля", "link")
        assert budget.input_value() == "250000"
        check(".numbers strong", "239899")
        assert page.get_by_role("button", name="Показать план и факт").is_visible()
        assert not errors, errors[:4]
    video = page.video
    ctx.close()
    if args.record:
        video.save_as(args.record)
    browser.close()
    print("OK", round(monotonic() - start, 1), "seconds")
