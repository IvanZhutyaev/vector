"""Offline checks for the load runner itself."""
import json
import unittest
from unittest.mock import Mock, patch

import acceptance as load


class WorkloadTests(unittest.TestCase):
    def setUp(self):
        self.tenants = [load.Tenant("token-" + key, "shop-" + key, key, "doc-" + key, "diag-" + key)
                        for key in ("a", "b")]

    @staticmethod
    def replies(tenant):
        return {
            "/management": {"company": tenant.name},
            "/team": {"owned": [{"id": tenant.company_id, "name": tenant.name}], "shared": []},
            "/knowledge": [{"id": tenant.document_id}],
            "/diagnostics": [{"id": tenant.diagnostic_id}],
        }

    def test_foreign_or_mixed_data_fails_each_route(self):
        owner, other = self.tenants
        for path, data in self.replies(other).items():
            with self.subTest(path=path), self.assertRaises(RuntimeError):
                owner.check(path, data)
        for path in ("/knowledge", "/diagnostics"):
            with self.assertRaises(RuntimeError):
                owner.check(path, self.replies(owner)[path] + self.replies(other)[path])

    def test_warmups_are_excluded_and_connections_closed(self):
        connections = [Mock(), Mock()]
        data = {t.token: self.replies(t) for t in self.tenants}
        with patch.object(load, "request", side_effect=lambda _, path, token: data[token][path]) as send:
            report = load.measure(Mock(side_effect=connections), self.tenants, 2, 3)
        self.assertEqual(send.call_count, 32)
        self.assertEqual(report["requests"], 24)
        self.assertEqual(set(report["endpoints"]), set(load.PATHS))
        self.assertTrue(all(entry["requests"] == 6 for entry in report["endpoints"].values()))
        self.assertEqual({c.kwargs["token"] for c in send.call_args_list}, set(data))
        self.assertNotIn("token-", json.dumps(report))
        for connection in connections:
            connection.close.assert_called_once()

    def test_slow_endpoint_cannot_hide_behind_fast_ones(self):
        fast = [1] * 100
        slow = [1] * 94 + [1000.01] * 6
        self.assertEqual(load.percentiles(slow)["p95_ms"], 1000.01)
        self.assertEqual(load.percentiles(fast + slow)["p95_ms"], 1)
        with self.assertRaisesRegex(SystemExit, "/knowledge"):
            load.check_budget({"endpoints": {"/knowledge": load.percentiles(slow)}})
        load.check_budget({"endpoints": {"/team": load.percentiles([1000])}})

    def test_errors_and_cacheable_responses_are_rejected(self):
        for status, cache, success in [(503, "no-store", False), (200, "public", True), (200, "no-store", False)]:
            conn = Mock()
            response = conn.getresponse.return_value
            response.status = status
            response.headers = {"Cache-Control": cache}
            response.read.return_value = json.dumps({"success": success, "data": []})
            with self.subTest(status=status, cache=cache), self.assertRaises(RuntimeError):
                load.request(conn, "/knowledge")
