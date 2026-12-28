#!/usr/bin/env python3
"""Tests of owasp.py: that it finds flaws in a careless server, and that no
finding or broken tool can pass unseen."""
import http.server
import json
import tempfile
import threading
import types
import unittest
import unittest.mock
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
    OTHER = {"pinned-actions", "pinned-images", "package-checksums", "api-list"}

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


class OnlyThrowawayStacks(unittest.TestCase):
    def refused(self, *pages):
        """Whether the scan stops for a game with these pages of users."""
        def send(method, path, body, cookie):
            page = int(path.partition("after=")[2] or 0)
            users = [{"name": n, "state": state, "admin": admin} for n, state, admin in pages[page]]
            return owasp.Answer(200, {}, json.dumps({"users": users, "next": str(page + 1) if page + 1 < len(pages) else ""}))
        with unittest.mock.patch.object(owasp, "send", send):
            try:
                owasp.refuse_real_players("session")
            except RuntimeError:
                return True
        return False

    TESTS = [("Admin", "accepted", True), ("Sample Gita", "accepted", False), ("Owasp0a1b2c", "accepted", False),
             ("Maya123456789", "blocked", False), ("' OR 1", "waiting", False)]

    def test_a_game_with_real_players_is_refused(self):
        self.assertTrue(self.refused([("Anna", "accepted", False)]))
        self.assertTrue(self.refused([("Anna", "blocked", False)]))
        self.assertTrue(self.refused(self.TESTS, [("Anna", "accepted", False)]), "on the second page")

    def test_sample_and_test_players_are_allowed(self):
        self.assertFalse(self.refused(self.TESTS, self.TESTS))

    def test_the_scan_needs_a_confirmation(self):
        with unittest.mock.patch.dict("os.environ", {"OWASP_THROWAWAY": ""}), self.assertRaises(RuntimeError):
            owasp.probe(Path("unused"))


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

    ALERT = {"pluginid": "1", "alert": "SQL Injection", "riskcode": "3", "confidence": "2", "tags": [{"tag": "OWASP_2025_A05"}],
             "instances": [{"method": "GET", "uri": owasp.URL.geturl() + "/x", "request-header": "Cookie: uno_session=s3cret"}]}
    LOG = "Job activeScan finished, time taken: 00:01:00\nAutomation plan succeeded!\n"

    def zap(self, sites=None, log=LOG, plan_errors=()):
        """Cleans and reads a ZAP result. Returns the findings, the errors and every byte that is left."""
        with tempfile.TemporaryDirectory() as d:
            out = Path(d)
            (out / "zap").mkdir()
            sites = [{"@name": owasp.URL.geturl(), "alerts": [self.ALERT]}] if sites is None else sites
            (out / "zap/zap.json").write_text(json.dumps({"site": sites, "afPlanErrors": list(plan_errors)}))
            (out / "zap/plan.yaml").write_text("uno_session=s3cret")
            (out / "zap.log").write_text(log + "Cookie: uno_session=s3cret")
            (out / "state.json").write_text(json.dumps({"secrets": {"a session": "s3cret"}}))
            owasp.clean(out)
            errors = []
            found = owasp.zap_results(out, errors)
            return found, errors, "".join(f.read_text() for f in out.rglob("*") if f.is_file())

    def test_zap_alerts_are_read_with_their_category(self):
        found, errors, _ = self.zap()
        self.assertEqual([(f["severity"], f["categories"], f["details"]) for f in found], [("High", ["A05"], ["GET /x"])])
        self.assertEqual(errors, [])

    def test_published_files_hold_no_session(self):
        left = self.zap()[2]
        self.assertIn("SQL Injection", left)
        self.assertNotIn("s3cret", left)

    def test_a_damaged_result_leaves_no_session_and_never_passes(self):
        for name, content in {"cut off": '{"site": [{"x": "s3cret', "no site": '{"x": "s3cret"}'}.items():
            with self.subTest(name), tempfile.TemporaryDirectory() as d:
                out = Path(d)
                (out / "zap").mkdir()
                for file, text in {"zap/zap.json": content, "zap/plan.yaml": "s3cret", "zap.log": self.LOG + "s3cret",
                                   "state.json": '{"secrets": {"a session": "s3cret"}}'}.items():
                    (out / file).write_text(text)
                owasp.clean(out)
                self.assertNotIn("s3cret", "".join(f.read_text() for f in out.rglob("*") if f.is_file()))
                errors = []
                owasp.zap_results(out, errors)
                self.assertTrue(errors)

    def test_a_zap_scan_that_did_not_finish_never_passes(self):
        for name, args in {"no site": {"sites": []}, "another site": {"sites": [{"@name": "https://other", "alerts": []}]},
                           "failed plan": {"plan_errors": ["x"]}, "stopped": {"log": ""},
                           "cut short": {"log": self.LOG.replace("00:01:00", f"00:{owasp.ZAP_MINUTES:02}:01")}}.items():
            with self.subTest(name):
                self.assertTrue(self.zap(**args)[1])

    def test_semgrep_errors_never_pass(self):
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "semgrep.json").write_text(json.dumps({"results": [], "errors": [{"level": "error"}], "paths": {"scanned": ["a"]}}))
            errors = []
            owasp.semgrep_results(Path(d), errors)
        self.assertTrue(errors)


if __name__ == "__main__":
    unittest.main()
