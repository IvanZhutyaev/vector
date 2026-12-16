"""Optional Linux/Chromium check. Only trusts the offline Caddy CA in a disposable profile."""
from pathlib import Path
import json
import os
import secrets
import subprocess
import tempfile
import ssl
import urllib.request
from zipfile import ZipFile

from playwright.sync_api import sync_playwright

url = "https://localhost:58443"
ca = Path(".operations/offline/ca.pem").resolve()
tls = ssl.create_default_context(cafile=str(ca))
email, password = secrets.token_hex(10)+"@test.invalid", secrets.token_hex(18)


def post(path, payload, token=""):
    req = urllib.request.Request(url+"/api/v1/"+path, data=json.dumps(payload).encode(),
                                 headers={"Authorization":"Bearer "+token, "Content-Type":"application/json"})
    with urllib.request.urlopen(req, context=tls, timeout=12) as res:
        return json.load(res)["data"]


with tempfile.TemporaryDirectory() as home, sync_playwright() as driver:
    for directory in (".pki/nssdb", ".local/share/pki/nssdb"):
        folder = Path(home, directory)
        folder.mkdir(parents=True)
        cmd = ["certutil", "-d", "sql:" + str(folder)]
        subprocess.run(cmd+["-N", "--empty-password"], check=True)
        subprocess.run(cmd+["-A", "-t", "C,,", "-n", "vector-offline", "-i", str(ca)], check=True)
    browser = driver.chromium.launch(executable_path="/usr/bin/chromium", headless=True,
        env={**os.environ, "HOME":home, "XDG_DATA_HOME":str(Path(home, ".local/share"))})
    page = browser.new_page(viewport={"width":1360,"height":920})
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.on("response", lambda r: errors.append((r.url, r.status)) if r.status >= 400 else None)
    page.set_default_timeout(12000)
    page.goto(url+"/login")
    user = post("auth/register", dict(email=email,password=password,first_name="Антон",
                                      last_name="Тестов",role="customer"))
    post("companies", dict(name="Кофейня «Апрель»",industry="cafe",description="Приёмка",
                           employee_count=15), user["tokens"]["access_token"])
    page.locator("input[type=email]").fill(email)
    page.locator("input[type=password]").fill(password)

    def click(label, role="button"):
        page.get_by_role(role, name=label, exact=True).click()

    def layout():
        page.wait_for_timeout(350)
        assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
        assert not errors, errors

    click("Войти")
    page.wait_for_url("**/dashboard")
    page.locator(".offline-notice").wait_for()
    layout()
    click("Свернуть меню")
    page.reload()
    click("Развернуть меню")
    page.keyboard.press("Control+k")
    search = page.get_by_role("combobox", name="Поиск разделов и задач")
    search.fill("нет такого раздела")
    page.get_by_text("Совпадений нет.", exact=False).wait_for()
    search.fill("npv")
    page.keyboard.press("Enter")
    page.wait_for_url("**/finance")
    page.locator("#content:focus").wait_for()
    page.set_viewport_size({"width":390, "height":844})
    click("Уведомления")
    page.get_by_role("dialog", name="Уведомления").wait_for()
    page.keyboard.press("Escape")
    page.locator(".notif-bell:focus").wait_for()
    click("Открыть меню")
    click("Аналитика", "link")
    page.wait_for_url("**/management")
    page.locator("dialog[open]").wait_for(state="hidden")
    click("Пример отчёта")
    for label, ext in (("PDF", "pdf"), ("Word", "docx"), ("Excel", "xlsx")):
        click("Скачать отчёт")
        dialog = page.get_by_role("dialog", name="Скачать отчёт")
        assert "Учебные данные" in dialog.inner_text()
        layout()
        with page.expect_download(timeout=30000) as ready:
            dialog.get_by_role("button", name=label).click()
        file = ready.value
        assert file.suggested_filename.startswith("vector-demo-management-")
        assert file.suggested_filename.endswith("." + ext)
        if ext == "pdf":
            assert file.path().read_bytes().startswith(b"%PDF-")
        else:
            with ZipFile(file.path()) as archive:
                xml = archive.read("word/document.xml" if ext == "docx" else "xl/sharedStrings.xml")
                assert "Нагрузка отделов за месяц" in xml.decode("utf-8")
    months = page.locator(".history .columns button")
    months.last.focus()
    page.keyboard.press("Home")
    page.keyboard.press("ArrowRight")
    assert months.nth(1).get_attribute("aria-pressed") == "true"
    layout()
    page.set_viewport_size({"width":1360,"height":920})
    click("Обзор", "link")
    click("Аудит документа","link")
    click("Пример аудита")
    click("Сохранить в базе")
    click("Запустить аудит")
    page.locator(".audit .ranking").wait_for()
    layout()
    page.set_viewport_size({"width":390, "height":844})
    layout()
    click("Обсудить приоритеты","link")
    assert "автоматизировать" in page.get_by_label("Вопрос копилоту").input_value()
    click("Отправить вопрос")
    page.locator(".fact-line").first.wait_for()
    assert "100 ч/мес" in page.locator(".fact-line").first.inner_text()
    page.locator(".fact-line button").first.click()
    assert "Нагрузка отделов" in page.locator(".citation.open").inner_text()
    layout()
    click("Сравнить бюджеты")
    for i, value in enumerate([100,900,50,14000,180000,240000]):
        page.locator(".scenario input").nth(i).fill(str(value))
    assert "-60000" in "".join(page.locator(".scenario [role=status]").inner_text().split())
    layout()
    click("Открыть источник","link")
    page.wait_for_url("**/knowledge?document=*")
    page.locator(".console h2").filter(has_text="Нагрузка отделов за месяц").wait_for()
    layout()
    # Fresh browser context, no token shared with the existing company.
    page = browser.new_page(viewport={"width": 1360, "height": 920})
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.on("response", lambda r: errors.append((r.url, r.status)) if r.status >= 400 else None)
    page.goto(url + "/demo")
    page.locator(".summary-strip").filter(has_text="180 ч").wait_for()
    nodes = page.locator(".process-node")
    nodes.first.focus()
    page.keyboard.press("ArrowRight")
    assert nodes.nth(1).get_attribute("aria-pressed") == "true"
    page.keyboard.press("ArrowLeft")
    page.keyboard.press("ArrowDown")
    assert nodes.nth(2).get_attribute("aria-pressed") == "true"
    page.set_viewport_size({"width":1366,"height":768})
    layout()
    summary = page.locator(".summary-strip").bounding_box()
    assert summary["y"] + summary["height"] <= 768
    click("Схема процесса", "link")
    page.locator(".strip").filter(has_text="100 ч").wait_for()
    click("Режим показа")
    page.set_viewport_size({"width":1280, "height":720})
    layout()
    assert page.locator(".pair").last.bounding_box()["y"] + page.locator(".pair").last.bounding_box()["height"] <= 720
    click("Исходные замеры")
    assert "Замер 2" in page.locator("dialog[open]").inner_text()
    page.keyboard.press("Escape")
    page.locator("dialog[open]").wait_for(state="hidden")
    click("Завершить показ")
    click("Изменить этап")
    page.locator("fieldset input[type=number]").last.fill("2")
    click("Сохранить")
    page.locator(".strip").filter(has_text="80 ч").wait_for()
    click("Карта бизнеса", "link")
    page.locator(".summary-strip").filter(has_text="160 ч").wait_for()
    click("Схема", "link")
    click("Сбросить параметры")
    click("Карта бизнеса", "link")
    page.locator(".summary-strip").filter(has_text="180 ч").wait_for()
    page.locator(".profile.text-button").click()
    click("Создать «Север» и перейти к аудиту")
    page.get_by_text("12 / 20", exact=True).wait_for(timeout=90000)
    click("Запустить аудит")
    page.locator(".ranking button").first.filter(has_text="100 ч").wait_for(timeout=110000)
    assert page.locator(".ranking button").count() == 4
    click("Смоделировать процесс")
    page.locator(".strip").filter(has_text="100 ч").wait_for()
    click("Изменить этап")
    page.locator("fieldset input[type=number]").last.fill("2")
    click("Сохранить")
    page.locator(".strip").filter(has_text="80 ч").wait_for()
    click("Закрыть модель")
    assert "100 ч" in page.locator(".ranking button").first.inner_text()
    page.locator(".console .hint").click()
    page.locator(".conflict").wait_for()
    for i, hours in enumerate(("24", "48"), 1):
        assert hours in page.locator(".result").inner_text()
        click("К источнику " + str(i))
        assert "Версия 1" in page.locator(".source.open").inner_text()
    layout()
    page.set_viewport_size({"width":390, "height":844})
    layout()
    # The offline reset opens an isolated session and never deletes the first company.
    page.set_viewport_size({"width":1366, "height":768})
    original = page.url
    page.goto(url + "/demo")
    page.locator(".profile.text-button").click()
    with page.expect_popup() as popup:
        click("Новый «Север»", "link")
    fresh = popup.value
    fresh.get_by_role("button", name="Создать «Север» и перейти к аудиту").click()
    fresh.get_by_text("12 / 20", exact=True).wait_for(timeout=90000)
    assert fresh.url.split("document=")[1].split("&")[0] not in original
    fresh.close()
    page.goto(original)
    page.get_by_text("12 / 20", exact=True).wait_for()
    assert not errors, errors
    browser.close()
    print("Chromium HTTPS desktop/mobile journey OK")
