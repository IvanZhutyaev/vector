import unittest
from unittest.mock import patch
from fastapi import HTTPException
from fastapi.testclient import TestClient
from app import __version__
from app.main import app
from app.api.internal import internal_diagnostic_complete, _dialogue_events
from app.core.config import Settings, settings
from app.core import llm
from app.schemas.internal import InternalDiagnosticRequest


class ServiceMetadata(unittest.TestCase):
    def test_api_version_matches_package(self):
        self.assertEqual(app.version, __version__)

    def test_browser_origins_are_not_granted_access(self):
        client = TestClient(app)
        origin = {"Origin": "https://example.org"}
        response = client.get("/health", headers=origin)
        self.assertEqual(response.status_code, 200)
        self.assertNotIn("access-control-allow-origin", response.headers)
        preflight = client.options("/internal/diagnostics/messages", headers={
            **origin, "Access-Control-Request-Method": "POST",
        })
        self.assertNotIn("access-control-allow-origin", preflight.headers)


class ProductionMode(unittest.TestCase):
    def test_requires_gigachat_and_encoder(self):
        base = dict(APP_ENV="production", USE_MOCK=0, GIGACHAT_AUTH_KEY="test",
                    RAG_LLM_URL="", RAG_ENCODER_DIR="/models")
        Settings(_env_file=None, **base).validate_release()
        for bad in (dict(USE_MOCK=1), dict(GIGACHAT_AUTH_KEY=""), dict(RAG_ENCODER_DIR=""),
                    dict(RAG_LLM_URL="http://llm")):
            with self.assertRaises(ValueError):
                Settings(_env_file=None, **{**base, **bad}).validate_release()

    def test_failed_provider_cannot_create_a_demo_report(self):
        request = InternalDiagnosticRequest(diagnostic_id="release", message="Сроки")
        with (patch.object(settings, "APP_ENV", "production"),
              patch.object(settings, "USE_MOCK", 0),
              patch.object(settings, "GIGACHAT_AUTH_KEY", "synthetic"),
              patch.object(llm, "get_access_token", side_effect=TimeoutError),
              patch.object(llm, "get_mock_response") as mock):
            with self.assertRaises(HTTPException) as exc:
                internal_diagnostic_complete(request)
            self.assertEqual(exc.exception.status_code, 503)
            self.assertEqual(list(_dialogue_events(request))[-1]["type"], "error")
            mock.assert_not_called()

    def test_invalid_provider_payload_does_not_finalize(self):
        with (patch.object(settings, "APP_ENV", "production"),
              patch("app.api.internal.ask_llm", return_value=("{}", "gigachat", None))):
            with self.assertRaises(HTTPException) as exc:
                internal_diagnostic_complete(InternalDiagnosticRequest(diagnostic_id="release"))
            self.assertEqual(exc.exception.status_code, 503)
