"""Run the public demo journey from /vector/ locally or against a published Pages URL."""
import argparse
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from threading import Thread
from urllib.parse import urldefrag

from playwright.sync_api import sync_playwright


@contextmanager
def site(url):
    if url:
        yield url.rstrip("/") + "/"
        return
    folder = Path(__file__).resolve().parents[2] / "frontend/dist/pages"
    entry = folder / "index.html"
    assert list(folder.iterdir()) == [entry] and not entry.is_symlink(), "Publish only index.html"
    html = entry.read_bytes()
    assert b"connect-src 'none'" in html and b"script-src 'sha256-" in html
    assert b"Manrope Project Authors" in html and b"vector-license" in html and b"/assets/" not in html

    class Demo(BaseHTTPRequestHandler):
        def do_GET(self):
            if self.path != "/vector/":
                self.send_error(404)
                return
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.end_headers()
            self.wfile.write(html)

    with ThreadingHTTPServer(("127.0.0.1", 0), Demo) as server:
        Thread(target=server.serve_forever, daemon=True).start()
        try:
            yield f"http://127.0.0.1:{server.server_port}/vector/"
        finally:
            server.shutdown()


def journey(browser, base, width, height):
    mobile = width < 600
    ctx = browser.new_context(viewport={"width": width, "height": height}, is_mobile=mobile,
                              has_touch=mobile, reduced_motion="reduce", service_workers="block")
    errors = []

    def restrict(route):
        req = route.request
        if req.resource_type == "document" and urldefrag(req.url).url == base:
            route.continue_()
        else:
            errors.append(f"Unexpected {req.resource_type} request to {req.url[:120]}")
            route.abort()

    ctx.route("**/*", restrict)
    # A portfolio visitor may have all browser storage disabled.
    ctx.add_init_script("""for (const name of ['localStorage','sessionStorage']) {
      Object.defineProperty(window, name, {get(){throw new Error('Storage disabled')}})
    }""")
    page = ctx.new_page()
    page.set_default_timeout(6000)
    page.on("pageerror", lambda exc: errors.append(str(exc)))
    page.on("console", lambda msg: errors.append(msg.text[:240]) if msg.type == "error" else None)

    def visit(fragment):
        response = page.goto(base + fragment, timeout=30000)
        if response:
            assert response.status == 200, response.status

    def click(label, role="button"):
        control = page.get_by_role(role, name=label, exact=True)
        if mobile:
            control.tap()
        else:
            control.click()

    def check(selector, value):
        target = page.locator(selector).first
        target.wait_for()
        text = target.inner_text()
        assert value in "".join(text.split()), (value, text)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (width, page.url)
        assert not errors, errors

    try:
        visit("")
        check(".summary-strip", "180ч")
        check(".demo-scope", "безсерверногоИИ")
        check(".process-forecast", "31000₽")
        check(".summary-strip", "25000₽")
        check(".summary-insight", "6000₽")
        page.locator(".map-help summary").click()
        check(".map-breakdown", "31000₽")
        assert page.locator(".map-breakdown tbody tr").count() == 4
        page.locator(".map-help summary").click()
        click("Гид по демо")
        check("dialog[open]", "100до80")
        click("Закрыть гид")
        click("Схема процесса", "link")
        check(".strip", "100ч")
        assert page.url == base + "#/demo#process", page.url
        page.reload(timeout=30000)
        check(".strip", "100ч")
        click("Изменить этап")
        page.locator("fieldset input[type=number]").last.fill("2")
        click("Сохранить")
        check(".strip", "80ч")
        click("Сбросить параметры")
        check(".strip", "100ч")
        click("Расчёт и ТЗ", "link")
        click("Посмотреть план")
        click("Сформировать ТЗ")
        check(".demo-editor", "8→3мин")
        click("Пилот", "link")
        click("Смоделировать пилот")
        page.locator("#elapsed").fill("3")
        page.locator("#mistakes").fill("5")
        check(".pilot-panel[aria-live]", "Нужнадоработка")
        page.locator("#mistakes").fill("2")
        check(".pilot-panel[aria-live]", "Цельдостигнута")
        click("Вернуться на карту", "link")
        click("Пример подбора портфеля", "link")
        check(".numbers strong", "239899")
        page.get_by_label("Бюджет внедрения, ₽").fill("180000")
        click("Подобрать портфель")
        check(".numbers strong", "165156")
        with page.expect_navigation(wait_until="load", timeout=30000):
            click("Сбросить демо")
        check(".summary-strip", "180ч")
        # Fresh document navigations, not in-app links or a server-side SPA rewrite.
        for fragment, selector, text in [
            ("#/demo#pilot", "h1", "Подборисполнителя"),
            ("#/demo#estimate", ".demo-editor", "Расчёт"),
            ("#/demo/finance", ".numbers strong", "239899"),
        ]:
            page.goto("about:blank")
            visit(fragment)
            check(selector, text)
        print(f"OK {width}x{height}: map, process, estimate, pilot, budget, reset and direct links")
    finally:
        ctx.close()
        if errors:
            raise AssertionError(errors[:4])


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", help="Published demo root with the repository path, without a hash")
    args = parser.parse_args()
    with site(args.url) as base, sync_playwright() as pw:
        browser = pw.chromium.launch()
        for viewport in [(1366, 800), (390, 844)]:
            journey(browser, base, *viewport)
        browser.close()
