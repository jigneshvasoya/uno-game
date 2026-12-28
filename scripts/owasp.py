#!/usr/bin/env python3
"""Checks a running game against the OWASP Top 10:2025 and makes the report.

scripts/security.sh owasp runs the four steps in order, with OWASP ZAP and the
code scanners between them. Needs Python 3.11 or later and nothing else.

  owasp.py probe DIR   sign up test players, try the attacks below, and write ZAP's plan
  owasp.py after DIR   check the server and its log once ZAP has attacked it
  owasp.py clean DIR   delete the files that hold sessions and passwords
  owasp.py report DIR  make index.html and summary.md. Exits 1 on a finding that
                       needs work, 2 when a check could not run.

Only for a stack whose data can be thrown away: it signs up players, locks
names and sends attacks. OWASP_THROWAWAY=yes confirms that.

OWASP_URL           the stack on this computer (default https://localhost:8443)
UAT_ADMIN_NAME, UAT_ADMIN_PASSWORD  its admin
"""
import datetime
import html
import http.client
import json
import os
import re
import secrets
import ssl
import subprocess
import sys
import urllib.parse
import warnings
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
URL = urllib.parse.urlsplit(os.environ.get("OWASP_URL", "https://localhost:8443"))
CERT = ROOT / "var/certs/cert.pem"
API = ROOT / "design/api.md"
REGISTER = ROOT / "security/risk-register.md"
KNOWN = ROOT / "security/owasp/known-findings.txt"

TOP10 = {
    "A01": ("Broken Access Control", "A01_2025-Broken_Access_Control"),
    "A02": ("Security Misconfiguration", "A02_2025-Security_Misconfiguration"),
    "A03": ("Software Supply Chain Failures", "A03_2025-Software_Supply_Chain_Failures"),
    "A04": ("Cryptographic Failures", "A04_2025-Cryptographic_Failures"),
    "A05": ("Injection", "A05_2025-Injection"),
    "A06": ("Insecure Design", "A06_2025-Insecure_Design"),
    "A07": ("Authentication Failures", "A07_2025-Authentication_Failures"),
    "A08": ("Software or Data Integrity Failures", "A08_2025-Software_or_Data_Integrity_Failures"),
    "A09": ("Security Logging and Alerting Failures", "A09_2025-Security_Logging_and_Alerting_Failures"),
    "A10": ("Mishandling of Exceptional Conditions", "A10_2025-Mishandling_of_Exceptional_Conditions"),
}
TOP10_URL = "https://top10.owasp.org/2025/"
API10 = {
    "API1": "Broken Object Level Authorization",
    "API2": "Broken Authentication",
    "API3": "Broken Object Property Level Authorization",
    "API4": "Unrestricted Resource Consumption",
    "API5": "Broken Function Level Authorization",
    "API6": "Unrestricted Access to Sensitive Business Flows",
    "API7": "Server Side Request Forgery",
    "API8": "Security Misconfiguration",
    "API9": "Improper Inventory Management",
    "API10": "Unsafe Consumption of APIs",
}
API10_URL = "https://owasp.org/API-Security/editions/2023/en/0x11-t10/"
# Categories a tool cannot judge from outside, and what the report says instead.
API10_NOTES = {
    "API7": "Does not apply: the server fetches no address that a user gives it.",
    "API10": "Does not apply: the server uses no other API.",
}
SEVERITIES = ["Critical", "High", "Medium", "Low"]


# ---- Talking to the game

class Answer:
    def __init__(self, status, headers, body):
        self.status, self.headers, self.body = status, headers, body

    def header(self, name):
        return self.headers.get(name) or ""

    def json(self):
        try:
            return json.loads(self.body)
        except ValueError:
            return None

    def code(self):
        data = self.json()
        return data.get("error") if isinstance(data, dict) else None


def connect(context=None):
    if URL.scheme == "https":
        if context is None:
            context = ssl.create_default_context(cafile=CERT if CERT.exists() else None)
        return http.client.HTTPSConnection(URL.hostname, URL.port, timeout=15, context=context)
    return http.client.HTTPConnection(URL.hostname, URL.port, timeout=15)


def send(method, path, body=None, cookie=None, headers=None):
    """Sends one request. A body that is not bytes is sent as JSON."""
    if body is not None and not isinstance(body, bytes):
        body = json.dumps(body).encode()
    sent = {"Content-Type": "application/json"} | (headers or {})
    if cookie:
        sent["Cookie"] = cookie
    conn = connect()
    try:
        conn.request(method, path, body, sent)
        r = conn.getresponse()
        # The event stream never ends, so only its headers are read.
        stream = r.headers.get("Content-Type", "").startswith("text/event-stream")
        return Answer(r.status, r.headers, "" if stream else r.read().decode("utf-8", "replace"))
    finally:
        conn.close()


def first_view(cookie):
    """The first view of the table on the event stream."""
    conn = connect()
    try:
        conn.request("GET", "/api/events", headers={"Cookie": cookie} if cookie else {})
        r, event = conn.getresponse(), ""
        while line := r.readline().decode():
            if line.startswith("event: "):
                event = line[7:].strip()
            elif line.startswith("data: ") and event == "view":
                return json.loads(line[6:])
        raise RuntimeError("the event stream ended without a view")
    finally:
        conn.close()


def cookie_of(answer):
    return answer.header("Set-Cookie").split(";")[0]


def must(answer, status, what):
    if answer.status != status:
        hint = " (too many wrong passwords from an earlier run: restart the app)" if answer.status == 429 else ""
        raise RuntimeError(f"{what} answered {answer.status} {answer.code()}, not {status}{hint}")
    return answer


# ---- What the API list says

class Route:
    def __init__(self, method, path, who, what):
        self.method, self.who = method, who
        self.path, _, query = path.partition("?")
        self.params = re.findall(r"(\w+)=", query)
        # The fields named in the description, such as {name, password}.
        fields = re.search(r"`\{([\w, ]+)\}`", what)
        self.fields = fields.group(1).split(", ") if fields else []

    @property
    def concrete(self):
        return self.path.replace("{id}", "1")

    def __str__(self):
        return f"{self.method} {self.path}"


def read_routes():
    rows = re.findall(r"^\| `(\w+) (/api/[^`]+)` \| ([^|]+?) \| ([^|]+?) \|", API.read_text(), re.M)
    routes = [Route(*r) for r in rows]
    listed = len(re.findall(r"^\|[^|]*/api/", API.read_text(), re.M))
    if not routes or len(routes) != listed:
        raise RuntimeError(f"read {len(routes)} of the {listed} routes in {API}")
    known = ("Anyone", "Signed in", "Player", "History", "Admin", "Open admin area")
    for r in routes:
        if not r.who.startswith(known):
            raise RuntimeError(f"{r}: unknown kind of caller {r.who!r}")
    return routes


# ---- The checks

CHECKS = []


def check(id, name, severity, *categories, after=False):
    """Registers a check, which returns a list of problems. Categories are of
    the Top 10 (A01) and of the API Security Top 10 (API1)."""
    def add(f):
        CHECKS.append({"id": id, "name": name, "severity": severity, "categories": categories, "after": after, "run": f})
        return f
    return add


class Game:
    """The players the checks use."""

    def __init__(self):
        self.routes = read_routes()
        self.password = "harbor " + secrets.token_hex(6)
        self.canary = "canary " + secrets.token_hex(8)  # a wrong password, looked for in the log
        name, pw = admin_login()
        self.admin_password = pw
        self.admin_closed = cookie_of(must(send("POST", "/api/session", {"name": name, "password": pw}), 200, "the admin's sign-in"))
        self.admin = cookie_of(must(send("POST", "/api/session", {"name": name, "password": pw}), 200, "the admin's sign-in"))
        must(send("POST", "/api/admin/session", {"password": pw}, self.admin), 204, "opening the admin area")
        refuse_real_players(self.admin)
        self.player_name, self.player, player_id = self.sign_up()
        must(send("POST", f"/api/admin/users/{player_id}/accept", None, self.admin), 204, "accepting the test player")
        _, self.waiting, _ = self.sign_up()

    def sign_up(self):
        name = "Owasp" + secrets.token_hex(5)
        a = must(send("POST", "/api/players", {"name": name, "password": self.password}), 201, "a sign-up")
        return name, cookie_of(a), a.json()["id"]

    def refused(self, cookie, wanted, statuses):
        problems = []
        for r in filter(wanted, self.routes):
            a = send(r.method, r.concrete, {}, cookie)
            if a.status not in statuses:
                problems.append(f"{r} answered {a.status}")
        return problems


def admin_login():
    name, pw = os.environ.get("UAT_ADMIN_NAME"), os.environ.get("UAT_ADMIN_PASSWORD")
    if not (name and pw):
        raise RuntimeError("no admin: set UAT_ADMIN_NAME and UAT_ADMIN_PASSWORD. code/docker/.env holds only a hash of the password")
    return name, pw


def refuse_real_players(admin):
    """Stops before anything is changed when people play on this game. The
    sample users and the test players of this scan and of the UAT suite, whose
    names end in a long number, are not people. Waiting ones do not count,
    because the attacks of an earlier run leave some with odd names. So this
    helps against a mistake, but cannot promise to notice every real game."""
    after = ""
    while True:
        a = must(send("GET", f"/api/admin/users?after={urllib.parse.quote(after)}", None, admin), 200, "the list of users").json()
        for u in a["users"]:
            test = u["admin"] or re.match(r"Sample |Owasp", u["name"]) or re.search(r"\d{6,9}$", u["name"])
            if u["state"] != "waiting" and not test:
                raise RuntimeError("people play on this game: it has players that no test made. The scan would harm it, so nothing was changed")
        after = a.get("next") or ""
        if not after:
            return


def is_admin_route(r):
    return r.path.startswith("/api/admin/")


def is_player_route(r):
    return r.who.startswith("Player")


@check("visitor-access", "Visitors are refused on every route that needs an account", "High", "A01", "API5")
def _(g):
    return g.refused(None, lambda r: r.who not in ("Anyone", "History"), {401})


@check("waiting-access", "Players who are not accepted yet cannot play or administer", "High", "A01", "API5")
def _(g):
    return g.refused(g.waiting, lambda r: is_player_route(r) or is_admin_route(r), {403})


@check("player-access", "Players cannot use any admin route", "Critical", "A01", "API5")
def _(g):
    return g.refused(g.player, is_admin_route, {403})


@check("admin-area-access", "An admin who has not entered the password again cannot use the admin area", "High", "A01", "A07", "API5")
def _(g):
    return g.refused(g.admin_closed, lambda r: r.who == "Open admin area", {401})


@check("cross-site", "Requests sent by another website are refused", "High", "A01", "API8")
def _(g):
    problems = []
    for r in g.routes:
        if r.method == "GET":
            continue
        # Someone who may use the route, so that only the origin can be refused.
        cookie = g.admin if is_admin_route(r) else g.player
        a = send(r.method, r.concrete, {}, cookie, {"Origin": "https://attacker.example"})
        if a.status != 403 or "other sites" not in a.body:
            problems.append(f"{r} answered {a.status} to another website")
    a = send("GET", "/api/session", None, g.player, {"Origin": "https://attacker.example"})
    if a.header("Access-Control-Allow-Origin"):
        problems.append("another website may read the answers")
    return problems


@check("answer-fields", "Account and user lists never contain a password, hash or session", "High", "A01", "A04", "API3")
def _(g):
    problems = []
    for path in ("/api/session", "/api/admin/users", "/api/admin/activity", "/api/admin/game", "/api/ranking", "/api/games"):
        a = must(send("GET", path, None, g.admin), 200, path)
        found = re.search(r'"\w*(password|hash|token|secret|pin)\w*":"', a.body, re.I)
        if found or "$argon2" in a.body:
            problems.append(f"GET {path} contains {found.group(0) if found else 'a password hash'}")
    return problems


@check("chosen-fields", "A sign-up cannot make itself accepted or an admin", "Critical", "A01", "A08", "API3")
def _(g):
    name = "Owasp" + secrets.token_hex(5)
    a = send("POST", "/api/players", {"name": name, "password": g.password, "admin": True, "state": "accepted", "id": 1})
    data = a.json() or {}
    if a.status == 201 and (data.get("admin") or data.get("state") != "waiting"):
        return [f"the new account is {data.get('state')}, admin: {data.get('admin')}"]
    return []


@check("hidden-cards", "No player or visitor gets another player's cards", "Critical", "A01", "API1", "API3")
def _(g):
    name, other, player_id = g.sign_up()
    must(send("POST", f"/api/admin/users/{player_id}/accept", None, g.admin), 204, "accepting a test player")
    seats = {g.player_name: g.player, name: other}
    for cookie in seats.values():
        must(send("POST", "/api/game/join", None, cookie), 204, "joining the empty table")
    must(send("POST", "/api/game/start", None, g.player), 204, "starting a game")
    try:
        problems = []
        for viewer, cookie in {**seats, "a visitor": None, "an admin": g.admin}.items():
            view = first_view(cookie)
            if viewer in seats and not (view.get("you") or {}).get("hand"):
                raise RuntimeError("a player's own cards are not in their view, so this check would see nothing")
            problems += [f"{'a player' if viewer in seats else viewer} gets another player's cards" for p in view["players"] if "hand" in p]
            if viewer not in seats and (view.get("you") or {}).get("hand"):
                problems.append(f"{viewer} gets cards")
        return problems
    finally:
        for action in ("pause", "end"):
            must(send("POST", f"/api/game/{action}", None, g.player), 204, f"the {action} of the test game")


# https://owasp.org/www-project-secure-headers/
def header_check(id, name, severity, wrong):
    @check(id, name, severity, "A02", "API8")
    def _(g):
        return wrong(send("GET", "/"))


header_check("header-csp", "Pages say which scripts and frames are allowed (Content-Security-Policy)", "Medium",
             lambda a: [] if "default-src" in a.header("Content-Security-Policy") else ["the header is missing"])
header_check("header-frame", "Other websites cannot put the game in a frame", "Medium",
             lambda a: [] if "frame-ancestors" in a.header("Content-Security-Policy") or a.header("X-Frame-Options")
             else ["neither frame-ancestors nor X-Frame-Options is set"])
header_check("header-nosniff", "Browsers may not guess file types (X-Content-Type-Options)", "Low",
             lambda a: [] if a.header("X-Content-Type-Options") == "nosniff" else ["the header is missing"])

# The server leaves the header out for localhost, where it would also force HTTPS
# on every other program of the computer (DES-001, Security).
@check("header-hsts", "Browsers keep to HTTPS (Strict-Transport-Security)", "Low", "A02", "API8")
def _(g):
    problems = []
    if not send("GET", "/", headers={"Host": "uno.example"}).header("Strict-Transport-Security"):
        problems.append("the header is missing for a domain name")
    if send("GET", "/").header("Strict-Transport-Security"):
        problems.append("the header is sent for localhost")
    return problems


header_check("header-referrer", "Addresses of the game are not sent to other websites (Referrer-Policy)", "Low",
             lambda a: [] if a.header("Referrer-Policy") else ["the header is missing"])
header_check("header-version", "Answers do not name the server software", "Low",
             lambda a: [f"{h}: {a.header(h)}" for h in ("Server", "X-Powered-By", "Via") if a.header(h)])


@check("hidden-files", "Settings, source code and debug pages cannot be opened", "High", "A02", "API9")
def _(g):
    home = send("GET", "/").body
    problems = []
    for path in ("/.env", "/.git/config", "/.git/HEAD", "/debug/pprof/", "/debug/vars", "/metrics", "/dashboard/", "/api/rawdata",
                 "/ping", "/docker/.env", "/go.mod", "/package.json", "/../../etc/passwd", "/%2e%2e/%2e%2e/etc/passwd", "/assets/..%2f..%2fetc%2fpasswd"):
        a = send("GET", path)
        # Unknown addresses get the game's own page, or an error.
        if a.status == 200 and a.body != home:
            problems.append(f"GET {path} answered with {len(a.body)} characters")
    return problems


@check("api-list", "Every route of the server is in the API list, and so in this scan", "Medium", "A02", "API9")
def _(g):
    code = "".join((ROOT / "code/internal/server" / f).read_text() for f in ("server.go", "admin.go"))
    served = [f"{m} {re.sub(r':(\w+)', r'{\1}', p)}" for m, p in re.findall(r'\.(GET|POST|PUT|PATCH|DELETE)\("(/[^"]*)"', code) if p != "/healthz"]
    if len(served) == len(g.routes) and all(any(str(r).startswith(s.split()[0]) and r.path.endswith(s.split()[1]) for r in g.routes) for s in served):
        return []
    return [f"the server has {len(served)} routes and the list {len(g.routes)}, or their names differ"]


@check("directory-lists", "Folders do not list their files", "Low", "A01", "A02")
def _(g):
    folders = ["/assets/", "/themes/", "/cards/", "/fonts/"]
    return [f"GET {f} lists files" for f in folders if "<pre>" in send("GET", f).body]


@check("methods", "Unused HTTP methods are refused", "Low", "A02", "API8")
def _(g):
    return [f"{m} {p} answered {a.status}" for m in ("TRACE", "PUT", "DELETE", "CONNECTX")
            for p in ("/", "/api/ranking") if (a := send(m, p)).status < 400]


@check("no-store", "Browsers do not keep pages of the admin area", "Medium", "A02", "A04")
def _(g):
    return [f"GET {p} may be stored" for p in ("/api/admin/users", "/api/admin/activity")
            if "no-store" not in send("GET", p, None, g.admin).header("Cache-Control")]


@check("pinned-actions", "GitHub workflow steps are pinned to an exact commit", "Medium", "A03", "A08")
def _(g):
    return [f"{f.name}: {use}" for f in sorted((ROOT / ".github/workflows").glob("*.y*ml"))
            for use in re.findall(r"uses:\s*(\S+)", f.read_text())
            if not use.startswith("./") and not re.search(r"@[0-9a-f]{40}$", use)]


@check("pinned-images", "Docker base images are pinned to exact contents", "Low", "A03")
def _(g):
    problems = []
    for f in sorted((ROOT / "code/docker").rglob("Dockerfile")):
        text = f.read_text()
        stages = set(re.findall(r"^FROM \S+ AS (\S+)", text, re.M | re.I))
        problems += [f"{f.relative_to(ROOT)}: {image}" for image in re.findall(r"^FROM (\S+)", text, re.M)
                     if image not in stages and "@sha256:" not in image]
    return problems


@check("package-checksums", "Every package is locked to a checksum", "High", "A03", "A08")
def _(g):
    problems = []
    lock = json.loads((ROOT / "code/web/package-lock.json").read_text())
    for name, p in lock["packages"].items():
        if name and not p.get("link") and (not p.get("integrity") or not p.get("resolved", "").startswith("https://registry.npmjs.org/")):
            problems.append(f"npm: {name}")
    sums = (ROOT / "code/go.sum").read_text()
    for module, version in re.findall(r"^\s*(?:require )?([\w./-]+\.[\w./-]+) (v\S+)", (ROOT / "code/go.mod").read_text(), re.M):
        if f"{module} {version} h1:" not in sums:
            problems.append(f"Go: {module} {version}")
    return problems


@check("own-scripts", "The page loads scripts and styles from the game only", "Medium", "A03", "A08")
def _(g):
    return [f"the page loads {u}" for u in re.findall(r'(?:src|href)="([^"]+)"', send("GET", "/").body) if not re.match(r"/(?!/)", u)]


@check("tls", "Old, breakable versions of HTTPS are refused", "High", "A04")
def _(g):
    if URL.scheme != "https":
        return ["the game was not checked over HTTPS"]
    problems = []
    for version in (ssl.TLSVersion.TLSv1, ssl.TLSVersion.TLSv1_1):
        context = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        context.check_hostname, context.verify_mode = False, ssl.CERT_NONE
        context.set_ciphers("ALL:@SECLEVEL=0")
        with warnings.catch_warnings():
            warnings.simplefilter("ignore", DeprecationWarning)  # being old is the point
            context.minimum_version = context.maximum_version = version
        conn = connect(context)
        try:
            conn.connect()
            problems.append(f"{version.name} is accepted")
        except ssl.SSLError as e:
            # Only the server's own refusal counts, not a client that cannot ask.
            if "ALERT" not in str(e.reason).upper():
                raise
        finally:
            conn.close()
    return problems


@check("cookie", "The session cookie is kept from scripts, other websites and plain HTTP", "High", "A04", "A07", "API2")
def _(g):
    a = must(send("POST", "/api/session", {"name": g.player_name, "password": g.password}), 200, "a sign-in")
    flags = a.header("Set-Cookie").lower()
    return [f"{f} is missing" for f in ("httponly", "secure", "samesite=") if f not in flags]


@check("session-ids", "Session numbers are long, random and new at each sign-in", "High", "A04", "A07", "API2")
def _(g):
    seen = [cookie_of(send("POST", "/api/session", {"name": g.player_name, "password": g.password}, "uno_session=chosen-by-attacker")).partition("=")[2]
            for _ in range(5)]
    problems = [] if len(set(seen)) == 5 else ["the same session number was given twice"]
    # 22 characters of base64 or 32 of hex hold 128 bits.
    return problems + [f"a session number has {len(s)} characters" for s in seen[:1] if len(s) < 22 or s == "chosen-by-attacker"]


SQL = ["' OR '1'='1", "'; SELECT pg_sleep(4);--", "1; DROP TABLE players", "\\", "%27", "1 UNION SELECT 1,2,3"]


@check("sql", "SQL commands in names, searches and addresses do nothing", "Critical", "A05", "API8")
def _(g):
    problems = []
    for text in SQL:
        q = urllib.parse.quote(text, safe="")
        tries = [("GET", f"/api/admin/users?search={q}", None), ("GET", f"/api/admin/users?after={q}", None), ("GET", f"/api/games?before={q}", None),
                 ("GET", f"/api/games/{q}", None), ("GET", f"/api/players/{q}", None), ("GET", f"/api/admin/activity?before={q}", None),
                 ("POST", "/api/players", {"name": text, "password": g.password})]
        for method, path, body in tries:
            start = datetime.datetime.now()
            a = send(method, path, body, g.admin)
            slow = (datetime.datetime.now() - start).total_seconds() > 3.5
            if a.status >= 500 or slow or re.search(r"SQLSTATE|syntax error|pgx", a.body):
                problems.append(f"{method} {path} answered {a.status}" + (" after a wait" if slow else ""))
    everyone = send("GET", "/api/admin/users?search=" + urllib.parse.quote("' OR '1'='1"), None, g.admin).json()
    if (everyone or {}).get("users"):
        problems.append("a search for ' OR '1'='1 finds users")
    return problems


@check("script", "Names and themes cannot carry scripts or line breaks", "High", "A05")
def _(g):
    problems = []
    for text in ("<script>1</script>", "<img src=x>", "a\r\nSet-Cookie: x=1", "{{7*7}}", "${7*7}", "javascript:x"):
        a = send("POST", "/api/players", {"name": text, "password": g.password})
        if a.status == 201 and re.search(r"[<>{}$:]", a.json()["name"]):
            problems.append(f"the name {text!r} is accepted")
    a = send("GET", "/api/%0d%0aX-Injected:%201")
    if a.header("X-Injected"):
        problems.append("an address can add a header to the answer")
    return problems


@check("body-size", "Very large requests are refused", "Medium", "A06", "API4")
def _(g):
    a = send("POST", "/api/players", {"name": "Big", "password": "x" * 100_000})
    return [] if a.status in (400, 413) else [f"100 KB answered {a.status}"]


@check("sign-up-limit", "Sign-ups from one address are limited", "Medium", "A06", "API4", "API6", after=True)
def _(state):
    # Last, because no check can sign up after it. The stacks for this scan
    # allow more than the usual 10 an hour (SIGN_UPS_PER_HOUR).
    for _ in range(100):
        a = send("POST", "/api/players", {"name": "Owasp" + secrets.token_hex(5), "password": "harbor " + secrets.token_hex(6)})
        if a.status != 201:
            return [] if a.status == 429 else [f"a sign-up answered {a.status}, not 429"]
    return ["100 sign-ups in a row were all accepted"]


@check("weak-password", "Common and short passwords are refused", "High", "A07", "API2")
def _(g):
    problems = []
    for pw in ("password", "12345678", "qwerty123", "abc", "a" * 7, ""):
        a = send("POST", "/api/players", {"name": "Owasp" + secrets.token_hex(5), "password": pw})
        if a.status != 400:
            problems.append(f"{pw!r} answered {a.status}")
    return problems


@check("sign-in-lock", "Guessing a password is stopped after 5 tries, also from faked addresses", "High", "A07", "A06", "API2", "API4")
def _(g):
    name, _, _ = g.sign_up()
    codes = [send("POST", "/api/session", {"name": name, "password": g.canary}).status for _ in range(5)]
    if codes != [401] * 5:
        return [f"5 wrong passwords answered {codes}"]
    a = send("POST", "/api/session", {"name": name, "password": g.password}, headers={"X-Forwarded-For": "203.0.113.9"})
    return [] if a.status == 429 else [f"the 6th try answered {a.status}"]


@check("sign-out", "Signing out ends the session on the server", "High", "A07", "API2")
def _(g):
    session = cookie_of(must(send("POST", "/api/session", {"name": g.player_name, "password": g.password}), 200, "a sign-in"))
    send("DELETE", "/api/session", None, session)
    a = send("PUT", "/api/session/password", {}, session)
    return [] if a.status == 401 else [f"the old session still answers {a.status}"]


@check("changed-session", "A changed session cookie is refused", "Critical", "A08", "A07", "API2")
def _(g):
    name, _, value = g.player.partition("=")
    changed = value[:-2] + ("AA" if value[-2:] != "AA" else "BB")
    return [f"a session cookie of {what} answers {a.status}" for what, v in (("changed letters", changed), ("nothing", ""), ("a player number", "1"))
            if (a := send("PUT", "/api/session/password", {}, f"{name}={v}")).status != 401]


UNREADABLE = [b"{", b"[]", b'{"name":1,"password":2,"current":1,"on":"yes","startedAt":"x"}', b"\xff\xfe", b"[" * 3000, b""]
ODD = [b"null", b'{"name":"\\u0000","password":"\\u0000"}', b'{"type":"play","player":99999999999999999999}']


@check("broken-input", "Broken requests get a short error, without details of the program", "Medium", "A10", "A02", "API8")
def _(g):
    problems = []
    for r in g.routes:
        if r.method == "GET" or not (r.fields or r.path.endswith("/actions")):
            continue
        # These two count an empty password as a wrong one, and lock the account.
        bodies = UNREADABLE if r.path.endswith(("/session/password", "/admin/session")) else UNREADABLE + ODD
        path = r.path.replace("{id}", "wild-cancel" if "/features/" in r.path else "1")
        for body in bodies:
            a = send(r.method, path, body, g.admin if is_admin_route(r) else g.player)
            if a.status in (401, 403) and r.who != "Anyone" and a.code() not in ("not_in_game", "not_starter"):
                raise RuntimeError(f"{r} refused the caller ({a.code()}), so its input was not checked")
            if a.status >= 500 or a.status < 400 or a.code() is None:
                problems.append(f"{r} answered {a.status} to {body[:30]!r}")
            elif re.search(r"goroutine|\.go:\d|json:|panic|SQLSTATE", a.body):
                problems.append(f"{r} shows details of the program")
    for path in ("/api/games/99999999999999999999", "/api/games/-1", "/api/players/%00", "/api/games?before=x", "/api/nothing"):
        a = send("GET", path)
        if not 400 <= a.status < 500 or a.code() is None:
            problems.append(f"GET {path} answered {a.status}")
    return problems


def app_log():
    """What the app wrote since it was started."""
    if URL.hostname not in ("localhost", "127.0.0.1"):
        raise RuntimeError("the log can be read only for the stack on this computer")
    files = os.environ.get("COMPOSE_FILE", "code/docker/compose.yaml")
    r = subprocess.run(["docker", "compose", "logs", "--no-log-prefix", "app"], cwd=ROOT, env=os.environ | {"COMPOSE_FILE": files},
                       capture_output=True, text=True)
    if r.returncode != 0:
        raise RuntimeError("cannot read the server's log: " + r.stderr.strip()[-200:])
    if "listening on" not in r.stdout + r.stderr:
        raise RuntimeError("the server's log does not start with its first line, so it cannot be checked")
    return r.stdout + r.stderr


@check("log-events", "Wrong passwords are written to a security log", "Medium", "A09", after=True)
def _(state):
    must(send("POST", "/api/admin/session", {"password": admin_login()[1]}, state["cookie"]), 204, "opening the admin area")
    seen, before = set(), 0
    for _ in range(100):  # pages of 50: ZAP leaves many entries after ours
        page = must(send("GET", "/api/admin/security" + (f"?before={before}" if before else ""), None, state["cookie"]), 200, "the security log").json()
        seen |= {e["event"] for e in page["events"]}
        if {"wrong-password", "locked"} <= seen or not page["more"]:
            break
        before = page["events"][-1]["id"]
    return [f"the security log has no {e!r} entry" for e in ("wrong-password", "locked") if e not in seen]


@check("log-secrets", "The log holds no password or session", "High", "A09", "A04", after=True)
def _(state):
    log = app_log()
    return [f"the log contains {what}" for what, text in state["secrets"].items() if text in log]


@check("still-running", "The server still works after the attacks, and never crashed", "High", "A10", "API4", after=True)
def _(state):
    problems = [] if send("GET", "/healthz").status == 200 else ["the server no longer answers"]
    if re.search(r"(?m)panic|^goroutine \d", app_log()):
        problems.append("the log shows a crash")
    return problems


@check("attack-session", "The attack scan stayed signed in as an admin to the end", "Low", "A05", after=True)
def _(state):
    a = send("GET", "/api/admin/users", None, state["cookie"])
    if a.status != 200:
        raise RuntimeError(f"the admin's session answers {a.status}, so ZAP did not reach every route")
    return []


def run_checks(out, argument, after):
    results = []
    for c in CHECKS:
        if c["after"] != after:
            continue
        r = {k: c[k] for k in ("id", "name", "severity", "categories")} | {"problems": [], "error": ""}
        try:
            r["problems"] = c["run"](argument)
        except Exception as e:  # a check that broke must be shown, not end the others
            r["error"] = f"{type(e).__name__}: {e}"
        print("ERROR" if r["error"] else "FOUND" if r["problems"] else "ok   ", r["name"], r["error"])
        results.append(r)
    (out / f"checks-{'after' if after else 'before'}.json").write_text(json.dumps(results, indent=1))


# ---- ZAP

ZAP_MINUTES = 8  # a scan that takes this long was cut short, and is reported as not complete

# ZAP attacks every route in the API list except these.
NOT_FOR_ZAP = {
    "GET /api/events": "a stream that never ends",
    "DELETE /api/session": "would sign ZAP out",
    "DELETE /api/admin/session": "would close the admin area",
    "POST /api/admin/session": "wrong passwords would lock the area",
    "PUT /api/admin/features/{id}": "would close sign-ups and the history, and so the other routes",
}
EXAMPLES = {"on": True, "startedAt": "2026-01-01T00:00:00Z", "theme": "classic"}


def openapi(routes):
    paths = {}
    for r in routes:
        if str(r) in NOT_FOR_ZAP:
            continue
        op = {"responses": {"200": {"description": "ok"}}, "parameters": []}
        if "{id}" in r.path:
            op["parameters"].append({"name": "id", "in": "path", "required": True, "schema": {"type": "integer"}, "example": 1})
        for p in r.params:
            op["parameters"].append({"name": p, "in": "query", "schema": {"type": "string"}, "example": "1"})
        example = {f: EXAMPLES.get(f, "Owasp") for f in r.fields}
        if r.path.endswith("/actions"):
            example = {"type": "draw", "card": "red-7", "color": "red", "player": 1, "version": 1}
        if example:
            kinds = {bool: "boolean", int: "integer", str: "string"}
            schema = {"type": "object", "properties": {k: {"type": kinds[type(v)]} for k, v in example.items()}}
            op["requestBody"] = {"content": {"application/json": {"schema": schema, "example": example}}}
        paths.setdefault(r.path, {})[r.method.lower()] = op
    return {"openapi": "3.0.0", "info": {"title": "UNO", "version": "1"}, "servers": [{"url": URL.geturl()}], "paths": paths}


def zap_plan(cookie):
    """The plan for ZAP's automation framework. JSON is also YAML."""
    base = URL.geturl()
    return {
        "env": {"contexts": [{"name": "game", "urls": [base], "includePaths": [re.escape(base) + ".*"],
                              # Leaves out attacks on databases and languages the game does not use.
                              "technology": {"include": ["Db.PostgreSQL", "OS.Linux", "Language.JavaScript"]}}],
                "parameters": {"failOnError": True, "progressToStdout": True}},
        "jobs": [
            {"type": "replacer", "parameters": {"deleteAllRules": True},
             "rules": [{"description": "session", "matchType": "req_header", "matchString": "Cookie", "matchRegex": False, "replacementString": cookie}]},
            {"type": "openapi", "parameters": {"apiFile": "/zap/wrk/openapi.json", "targetUrl": base, "context": "game"}},
            {"type": "spider", "parameters": {"context": "game", "maxDuration": 1}},
            {"type": "passiveScan-wait", "parameters": {"maxDuration": 2}},
            {"type": "activeScan", "parameters": {"context": "game", "maxScanDurationInMins": ZAP_MINUTES},
             "policyDefinition": {"defaultStrength": "medium", "defaultThreshold": "medium"}},
            {"type": "passiveScan-wait", "parameters": {"maxDuration": 2}},
            {"type": "report", "parameters": {"template": "traditional-json-plus", "reportDir": "/zap/wrk", "reportFile": "zap.json"}},
        ],
    }


def probe(out):
    if os.environ.get("OWASP_THROWAWAY") != "yes":
        raise RuntimeError("this signs up players and attacks the game. Set OWASP_THROWAWAY=yes for a stack whose data can be thrown away; never use the game people play on")
    g = Game()
    run_checks(out, g, after=False)
    found = {"the admin's password": g.admin_password, "a player's password": g.password, "a wrong password": g.canary,
             "an admin's session": g.admin.partition("=")[2], "a player's session": g.player.partition("=")[2]}
    state = out / "state.json"
    state.touch(mode=0o600)
    state.write_text(json.dumps({"secrets": found, "cookie": g.admin}))
    # ZAP runs as another user, and may write only here.
    zap = out / "zap"
    zap.mkdir(exist_ok=True)
    zap.chmod(0o777)
    (zap / "openapi.json").write_text(json.dumps(openapi(g.routes), indent=1))
    (zap / "plan.yaml").write_text(json.dumps(zap_plan(g.admin), indent=1))


def after(out):
    run_checks(out, json.loads((out / "state.json").read_text()), after=True)


def clean(out):
    """Takes sessions, passwords and recorded answers out of the results, which
    are published. What cannot be cleaned is deleted, and the report then says
    that it is missing."""
    state, raw = out / "state.json", out / "zap/zap.json"
    try:
        values = list(json.loads(state.read_text())["secrets"].values())
    except (OSError, ValueError, KeyError):
        values = []
    try:
        short = shorten(json.loads(raw.read_text()))
    except (OSError, ValueError, KeyError, TypeError):
        short = None
    for f in (state, raw, out / "zap/plan.yaml"):
        f.unlink(missing_ok=True)
    if short:
        (out / "zap.json").write_text(json.dumps(short, indent=1))
    if not values:  # nothing to look for, so what may hold a session goes
        for name in ("zap.json", "zap.log"):
            (out / name).unlink(missing_ok=True)
    for f in filter(Path.is_file, out.rglob("*")):
        text = f.read_text(errors="replace")
        if any(v in text for v in values):
            for v in values:
                text = text.replace(v, "[REDACTED]")
            f.write_text(text)


def shorten(zap):
    """ZAP's results without the requests and answers it recorded."""
    return {"afPlanErrors": zap.get("afPlanErrors"), "site": [
        {"@name": site["@name"], "alerts": [
            {k: a.get(k) for k in ("pluginid", "alert", "riskcode", "confidence", "tags")}
            | {"instances": [{k: i[k] for k in ("method", "uri")} for i in a["instances"]]} for a in site["alerts"]]}
        for site in zap["site"]]}


# ---- The report

def finding(key, tool, name, severity, categories, details):
    return {"key": key, "tool": tool, "name": name, "severity": severity, "categories": list(categories), "details": details}


def read_json(path, errors, tool):
    try:
        return json.loads(path.read_text())
    except (OSError, ValueError):
        errors.append(f"{tool} left no readable result")
        return None


def own_results(out, errors):
    checks = []
    for name in ("before", "after"):
        checks += read_json(out / f"checks-{name}.json", errors, f"the checks {name} ZAP") or []
    if len(checks) != len(CHECKS):
        errors.append(f"{len(checks)} of {len(CHECKS)} checks ran")
    errors += [f"{c['name']}: {c['error']}" for c in checks if c["error"]]
    found = [finding("check:" + c["id"], "Own check", "Not met: " + c["name"], c["severity"], c["categories"], c["problems"]) for c in checks if c["problems"]]
    return checks, found


def zap_results(out, errors):
    data = read_json(out / "zap.json", errors, "OWASP ZAP") or {}
    log = (out / "zap.log").read_text() if (out / "zap.log").exists() else ""
    took = re.search(r"Job activeScan finished, time taken: (\d+):(\d+):", log)
    if "Automation plan succeeded!" not in log or data.get("afPlanErrors"):
        errors.append("OWASP ZAP did not finish its plan: see zap.log")
    elif not took or int(took[1]) * 60 + int(took[2]) >= ZAP_MINUTES:
        errors.append(f"OWASP ZAP's attack was cut short after {ZAP_MINUTES} minutes")
    sites = [s for s in data.get("site", []) if urllib.parse.urlsplit(s["@name"]).netloc == URL.netloc]
    if not sites:
        errors.append("OWASP ZAP did not reach the game")
    found = []
    for site in sites:
        for a in site["alerts"]:
            severity = {"3": "High", "2": "Medium", "1": "Low"}.get(a["riskcode"])
            # Informational alerts are hints for a person, and confidence 0
            # means that ZAP itself calls it a false positive.
            if severity is None or a["confidence"] == "0":
                continue
            tags = [t["tag"] for t in a.get("tags", [])]
            categories = sorted({t[-3:] for t in tags if re.fullmatch(r"OWASP_2025_A\d\d", t)}) or ["A02"]
            urls = sorted({f"{i['method']} {i['uri'].removeprefix(URL.geturl()) or '/'}" for i in a["instances"]})
            found.append(finding("zap:" + a["pluginid"], "OWASP ZAP", a["alert"], severity, categories, urls))
    return found


def semgrep_results(out, errors):
    data = read_json(out / "semgrep.json", errors, "Semgrep")
    found = []
    for r in (data or {}).get("results", []):
        meta = r["extra"]["metadata"].get("owasp", [])
        meta = [meta] if isinstance(meta, str) else meta
        categories = sorted({m[:3] for m in meta if re.match(r"A\d\d:2025", m)})
        severity = {"CRITICAL": "Critical", "ERROR": "High", "HIGH": "High", "WARNING": "Medium", "MEDIUM": "Medium"}.get(r["extra"]["severity"], "Low")
        rule = r["check_id"].split(".")[-1]
        found.append(finding(f"semgrep:{rule}:{r['path']}", "Semgrep", rule, severity, categories or ["A06"], [f"{r['path']}:{r['start']['line']}"]))
    if data is not None and not data["paths"]["scanned"]:
        errors.append("Semgrep scanned no files")
    if data is not None and data["errors"]:
        errors.append(f"Semgrep reported {len(data['errors'])} errors: see semgrep.json")
    return found


def trivy_results(out, errors):
    data = read_json(out / "trivy.json", errors, "Trivy")
    if data is not None and not data.get("Results"):
        errors.append("Trivy found no packages to check")
    return [finding("trivy:" + v["VulnerabilityID"], "Trivy", f"{v['VulnerabilityID']} in {v['PkgName']} {v['InstalledVersion']}",
                    v["Severity"].capitalize() if v["Severity"].capitalize() in SEVERITIES else "Low", ["A03"],
                    [f"{t['Target']}: " + (f"fixed in {v['FixedVersion']}" if v.get("FixedVersion") else "no fix yet")])
            for t in (data or {}).get("Results", []) for v in t.get("Vulnerabilities", [])]


def read_register():
    risks = {}
    for line in REGISTER.read_text().splitlines():
        cells = [c.strip() for c in line.strip("|").split(" | ")]
        if re.match(r"\| SEC-\d+ ", line) and len(cells) == 7:
            risks[cells[0]] = dict(zip(("finding", "severity", "source", "owner", "due", "status"), cells[1:]))
    if not risks:
        raise RuntimeError(f"cannot read {REGISTER}")
    return risks


def read_known():
    """Findings that were looked at, and the risks of each category that no
    check can find."""
    known, unseen = {}, {}
    for line in KNOWN.read_text().splitlines():
        if line.strip() and not line.startswith("#"):
            key, verdict, reason = line.split(None, 2)
            if not re.fullmatch(r"SEC-\d+|false-positive", verdict):
                raise RuntimeError(f"{KNOWN.name}: {key} needs a SEC number or false-positive, not {verdict!r}")
            if key.startswith("risk:"):
                unseen.setdefault(key.removeprefix("risk:"), []).append(verdict)
            else:
                known[key] = (verdict, reason)
    if set(unseen) - set(TOP10):
        raise RuntimeError(f"{KNOWN.name}: no such category: {set(unseen) - set(TOP10)}")
    return known, unseen


def judge(f, known, risks, today):
    """Sets state (new, late, known or dismissed) and why. New and late ones fail."""
    verdict, reason = known.get(f["key"], (None, ""))
    if verdict is None:
        return "new", "Not looked at yet"
    if verdict == "false-positive":
        return "dismissed", reason
    risk = risks.get(verdict)
    if risk is None:
        return "new", f"{verdict} is not in the risk register"
    if risk["status"].startswith("Accepted"):
        return "known", f"{verdict}, accepted by the owner"
    if risk["status"].startswith("Fixed"):
        return "new", f"{verdict} was fixed, and is back"
    if f["severity"] in ("Critical", "High") or risk["severity"] in ("Critical", "High"):
        return "late", f"{verdict}: must be fixed before a release"
    if risk["due"] < today:
        return "late", f"{verdict}: was due {risk['due']}"
    return "known", f"{verdict}, fix due {risk['due']}"


def report(out):
    errors = []
    checks, found = own_results(out, errors)
    found += zap_results(out, errors) + semgrep_results(out, errors) + trivy_results(out, errors)
    (known, unseen), risks = read_known(), read_register()
    now = datetime.datetime.now(datetime.timezone.utc)
    for f in found:
        f["state"], f["why"] = judge(f, known, risks, now.date().isoformat())
    found.sort(key=lambda f: (["new", "late", "known", "dismissed"].index(f["state"]), SEVERITIES.index(f["severity"]), f["name"]))
    commit = subprocess.run(["git", "rev-parse", "--short", "HEAD"], cwd=ROOT, capture_output=True, text=True).stdout.strip() or "unknown"
    dirty = bool(subprocess.run(["git", "status", "--porcelain"], cwd=ROOT, capture_output=True, text=True).stdout.strip())
    failing = [f for f in found if f["state"] in ("new", "late")]
    data = {"commit": commit + (" with changes" if dirty else ""), "date": now.strftime("%Y-%m-%d %H:%M UTC"), "checks": checks,
            "unseen": {c: [i for i in ids if i in risks and not risks[i]["status"].startswith(("Fixed", "Accepted"))] for c, ids in unseen.items()},
            "risks": risks, "findings": found, "errors": errors, "failing": len(failing), "open": len([f for f in found if f["state"] == "known"])}
    (out / "summary.md").write_text(markdown(data))
    (out / "index.html").write_text(page(data))
    print(headline(data))
    for f in failing:
        print(f"  {f['severity']}: {f['name']} [{f['key']}] {f['why']}\n    " + "\n    ".join(f["details"][:5]))
    for e in errors:
        print("  could not run: " + e)
    return 2 if errors else 1 if failing else 0


def headline(d):
    if d["errors"]:
        return f"Not complete: {len(d['errors'])} parts of the OWASP scan could not run"
    if d["failing"]:
        return f"{d['failing']} OWASP findings need work"
    return f"No Critical, High or new OWASP finding. {d['open']} known Medium or Low results are tracked in the risk register."


def category_row(d, category):
    checks = [c for c in d["checks"] if category in c["categories"]]
    found = [f for f in d["findings"] if category in f["categories"] and f["state"] != "dismissed"]
    passed = len([c for c in checks if not c["problems"] and not c["error"]])
    if any(c["error"] for c in checks):
        result = "Not complete"
    elif any(f["state"] in ("new", "late") for f in found):
        result = "Needs work"
    elif found or d["unseen"].get(category):
        result = "Known findings"
    else:
        result = "Passed" if checks else "Not checked"
    return result, passed, len(checks), found


def risk_ids(found, unseen=()):
    return sorted({m for f in found for m in re.findall(r"SEC-\d+", f["why"])} | set(unseen))


def rows(d):
    for id, (name, slug) in TOP10.items():
        yield f"{id}:2025", name, TOP10_URL + slug + "/", *category_row(d, id)


def api_rows(d):
    for id, name in API10.items():
        result, passed, total, found = category_row(d, id)
        yield f"{id}:2023", name, API10_NOTES.get(id) or f"{result}, {passed} of {total} checks passed" + "".join(f", {i}" for i in risk_ids(found))


def markdown(d):
    cell = lambda s: str(s).replace("|", "\\|")
    lines = ["# OWASP report", "", f"**{headline(d)}**", "", f"Commit `{d['commit']}`, {d['date']}.", "",
             "| OWASP Top 10:2025 | Result | Checks passed | Known findings |", "|---|---|---|---|"]
    for id, name, link, result, passed, total, found in rows(d):
        lines.append(f"| [{id}]({link}) {name} | {result} | {passed} of {total} | {', '.join(risk_ids(found, d['unseen'].get(id[:3], ()))) or 'none'} |")
    lines += ["", f"| [OWASP API Security Top 10:2023]({API10_URL}) | Result |", "|---|---|"]
    lines += [f"| {id} {name} | {text} |" for id, name, text in api_rows(d)]
    lines += ["", "| Finding | Severity | Found by | State |", "|---|---|---|---|"]
    lines += [f"| {cell(f['name'])} | {f['severity']} | {f['tool']} | {cell(f['why'])} |" for f in d["findings"]]
    if d["errors"]:
        lines += ["", "Could not run:", ""] + [f"- {e}" for e in d["errors"]]
    return "\n".join(lines) + "\n"


STYLE = """
:root{--bg:#f8fafc;--card:#fff;--ink:#1e293b;--soft:#64748b;--line:#e2e8f0;--good:#047857;--known:#b45309;--bad:#b91c1c}
@media(prefers-color-scheme:dark){:root{--bg:#0f172a;--card:#1e293b;--ink:#e2e8f0;--soft:#94a3b8;--line:#334155;--good:#34d399;--known:#fbbf24;--bad:#f87171}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:16px/1.5 system-ui,sans-serif}
main{max-width:960px;margin:0 auto;padding:32px 16px}h1{margin:0}h2{margin:40px 0 12px}a{color:inherit}
.soft{color:var(--soft)}.Passed,.ok{color:var(--good)}.Known,.known{color:var(--known)}.Needs,.Not,.new,.late{color:var(--bad)}.dismissed{color:var(--soft)}
details,.box{background:var(--card);border:1px solid var(--line);border-radius:8px;margin:8px 0;padding:12px 16px}
summary{cursor:pointer;display:flex;gap:12px;flex-wrap:wrap}summary b{flex:1 1 280px}ul{margin:8px 0;padding-left:20px}li{overflow-wrap:anywhere}
"""


def page(d):
    e = html.escape
    p = [f"<!doctype html><html lang='en'><head><meta charset='utf-8'><meta name='viewport' content='width=device-width,initial-scale=1'>"
         f"<title>OWASP report</title><style>{STYLE}</style></head><body><main><h1>OWASP report</h1>",
         f"<p><strong>{e(headline(d))}</strong></p><p class='soft'>UNO game, commit {e(d['commit'])}, {e(d['date'])}. Open a line for its checks.</p>"]
    if d["errors"]:
        p.append("<h2>Could not run</h2><ul class='box'>" + "".join(f"<li>{e(x)}</li>" for x in d["errors"]) + "</ul>")
    p.append("<h2>OWASP Top 10:2025</h2>")
    for id, name, link, result, passed, total, found in rows(d):
        cat = id[:3]
        items = "".join(f"<li class='{'known' if c['problems'] or c['error'] else 'ok'}'>{e(c['name'])}</li>" for c in d["checks"] if cat in c["categories"])
        extra = "".join(f"<li class='{f['state']}'>{e(f['name'])}: {e(f['why'])} ({f['tool']})</li>" for f in found if f["tool"] != "Own check")
        extra += "".join(f"<li class='known'>{e(d['risks'][i]['finding'])}: {i}, from the threat model or another review</li>" for i in d["unseen"].get(cat, ()))
        p.append(f"<details><summary><b>{id} {e(name)}</b><span class='{result}'>{result}</span><span class='soft'>{passed} of {total} checks passed</span></summary>"
                 f"<ul>{items}{extra}</ul><a href='{link}'>What this category means</a></details>")
    p.append(f"<h2><a href='{API10_URL}'>OWASP API Security Top 10:2023</a></h2><ul class='box'>")
    p += [f"<li>{id} {e(name)}: {e(text)}</li>" for id, name, text in api_rows(d)]
    p.append("</ul><h2>Findings</h2>" + ("" if d["findings"] else "<p>None.</p>"))
    for f in d["findings"]:
        more = len(f["details"]) - 10
        p.append(f"<details><summary><b>{e(f['name'])}</b><span>{f['severity']}</span><span class='{f['state']}'>{e(f['why'])}</span></summary>"
                 f"<p class='soft'>Found by {f['tool']}, {', '.join(f['categories'])}</p><ul>" + "".join(f"<li>{e(x)}</li>" for x in f["details"][:10])
                 + (f"<li>and {more} more</li>" if more > 0 else "") + "</ul></details>")
    p.append("<h2>What was used</h2><p class='box'>Own checks of the running game, an active scan by OWASP ZAP signed in as an admin, "
             f"without {e(', '.join(NOT_FOR_ZAP))}, "
             "Semgrep's OWASP Top Ten rules on the code, and Trivy on the packages. A scan finds known kinds of mistakes. "
             "Flaws in the design are in the threat model.</p></main></body></html>")
    return "".join(p)


def main():
    steps = {"probe": probe, "after": after, "clean": clean, "report": report}
    if len(sys.argv) != 3 or sys.argv[1] not in steps:
        print(__doc__, file=sys.stderr)
        return 2
    try:
        return steps[sys.argv[1]](Path(sys.argv[2])) or 0
    except (RuntimeError, OSError) as e:
        print(f"owasp: {e}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
