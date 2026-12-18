"""Smoke test the real Vue workspace through its same-origin proxy in CI."""
import secrets
from playwright.sync_api import sync_playwright

base = "http://127.0.0.1:5173"
email = secrets.token_hex(10) + "@example.invalid"
password = secrets.token_hex(20)
with sync_playwright() as pw:
    browser = pw.chromium.launch()
    page = browser.new_page(viewport={"width": 1366, "height": 800})
    errors = []
    page.on("pageerror", lambda exc: errors.append(str(exc)))
    registered = page.request.post(base + "/api/v1/auth/register", data={
        "email": email, "password": password, "role": "customer", "first_name": "Тест", "last_name": "Кабинет",
    })
    assert registered.status == 201, registered.status
    page.goto(base + "/dashboard")
    page.wait_for_url(base + "/login")
    page.locator("input[type=email]").fill(email)
    page.locator("input[type=password]").fill(password)
    with page.expect_response(base + "/api/v1/auth/login") as login:
        page.locator("button[type=submit]").click()
    assert login.value.ok
    access = login.value.json()["data"]["tokens"]["access_token"]
    page.wait_for_url(base + "/dashboard")
    page.reload()
    page.get_by_role("button", name="Выйти из аккаунта", exact=True).first.click()
    page.wait_for_url(base + "/login")
    assert page.request.get(base + "/api/v1/auth/me", headers={"Authorization": "Bearer " + access}).status == 401
    page.goto(base + "/dashboard")
    page.wait_for_url(base + "/login")
    assert not errors, errors
    browser.close()
    print("Login, reload, logout, session revocation and route protection OK")
