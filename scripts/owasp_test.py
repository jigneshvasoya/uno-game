#!/usr/bin/env python3
"""Tests of owasp.py: that it finds flaws in a careless server, and that no
finding or broken tool can pass unseen."""
import http.server
import json
import tempfile
import threading
import types
import unittest
import urllib.parse
from pathlib import Path

import owasp

TODAY = "2027-01-01"
OPEN = {"severity": "Medium", "due": "2027-03-28", "status": "Open"}


class Careless(http.server.BaseHTTPRequestHandler):
    """Lets anyone do anything, and shows its errors."""

    def answer(self):
        self.rfile.read(int(self.headers.get("Content-Length") or 0))
        body = b'{"id":1,"name":"<script>","password":"x","admin":true,"state":"accepted","users":[1],"debug":"<pre> SQLSTATE panic: main.go:1"}'
        if self.path == "/":
            body = b'<script src="https://cdn.example/x.js"></script>'
        if self.path == "/api/events":
            body = b'event: view\ndata: {"you":{"hand":["red-7"]},"players":[{"hand":["red-7"]}]}\n\n'
        no_content = self.path.startswith(("/api/game/", "/api/admin/users/"))
        self.send_response(204 if no_content else 201 if self.path == "/api/players" else 200)
        body = b"" if no_content else body
        self.send_header("Set-Cookie", "uno_session=1")
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    do_GET = do_POST = do_PUT = do_DELETE = do_TRACE = do_CONNECTX = answer

    def log_message(self, *args):
        pass


class FindsFlaws(unittest.TestCase):
    # These read files of the repository or the log, not the server's answers.
    OTHER = {"pinned-actions", "pinned-images", "package-checksums"}

    def test_every_check_fails_on_a_careless_server(self):
        server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Careless)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        url, owasp.URL = owasp.URL, urllib.parse.urlsplit(f"http://127.0.0.1:{server.server_port}")
        self.addCleanup(setattr, owasp, "URL", url)
        game = types.SimpleNamespace(
            routes=owasp.read_routes(), password="p", canary="c", player_name="n", player="uno_session=abcdef", waiting="uno_session=w",
            admin="uno_session=a", admin_closed="uno_session=b", sign_up=lambda: ("n", "uno_session=s", 1))
        game.refused = types.MethodType(owasp.Game.refused, game)
        for c in owasp.CHECKS:
            if not c["after"] and c["id"] not in self.OTHER:
                with self.subTest(c["id"]):
                    self.assertTrue(c["run"](game), "found nothing")


class Judging(unittest.TestCase):
    def judge(self, severity="Medium", verdict=("SEC-001", "reason"), **risk):
        f = {"key": "k", "severity": severity}
        return owasp.judge(f, {"k": verdict} if verdict else {}, {"SEC-001": OPEN | risk}, TODAY)[0]

    def test_a_tracked_finding_passes_until_it_is_due(self):
        self.assertEqual(self.judge(), "known")
        self.assertEqual(self.judge(due="2026-12-31"), "late")

    def test_an_unknown_finding_fails_whatever_its_severity(self):
        self.assertEqual(self.judge("Low", None), "new")

    def test_a_finding_marked_fixed_fails_when_it_is_back(self):
        self.assertEqual(self.judge(status="Fixed in PR 1"), "new")

    def test_high_and_critical_fail_unless_the_owner_accepted_them(self):
        self.assertEqual(self.judge("High"), "late")
        self.assertEqual(self.judge(severity="Critical"), "late")
        self.assertEqual(self.judge("High", status="Accepted by the owner"), "known")

    def test_a_number_that_is_not_in_the_register_fails(self):
        self.assertEqual(self.judge(verdict=("SEC-999", "reason")), "new")


class Reporting(unittest.TestCase):
    def test_missing_results_never_pass(self):
        with tempfile.TemporaryDirectory() as d:
            self.assertEqual(owasp.report(Path(d)), 2)
            self.assertIn("Not complete", (Path(d) / "summary.md").read_text())

    def test_every_top_10_category_has_a_check(self):
        covered = {c for check in owasp.CHECKS for c in check["categories"]}
        self.assertLessEqual(set(owasp.TOP10), covered)
        self.assertLessEqual(set(owasp.API10) - set(owasp.API10_NOTES), covered)

    def test_each_known_finding_names_a_real_check_and_risk(self):
        risks, checks = owasp.read_register(), {"check:" + c["id"] for c in owasp.CHECKS}
        for key, (verdict, _) in owasp.read_known()[0].items():
            self.assertTrue(not key.startswith("check:") or key in checks, key)
            self.assertTrue(verdict == "false-positive" or verdict in risks, verdict)
        for risk in sum(owasp.read_known()[1].values(), []):
            self.assertIn(risk, risks)

    def test_zap_alerts_are_read_with_their_category(self):
        alert = {"pluginid": "1", "alert": "SQL Injection", "riskcode": "3", "confidence": "2", "tags": [{"tag": "OWASP_2025_A05"}],
                 "instances": [{"method": "GET", "uri": owasp.URL.geturl() + "/x"}]}
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "zap").mkdir()
            (Path(d) / "zap/zap.json").write_text(json.dumps({"site": [{"@name": owasp.URL.geturl(), "alerts": [alert]}]}))
            found = owasp.zap_results(Path(d), [])
        self.assertEqual([(f["severity"], f["categories"], f["details"]) for f in found], [("High", ["A05"], ["GET /x"])])


if __name__ == "__main__":
    unittest.main()
