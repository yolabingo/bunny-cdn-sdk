"""Every request the clients make must exist in Bunny's saved spec, with the response type we claim
and only request fields that the spec has.

Catches endpoints that Bunny removes, renames or retypes when `poe api-specs` refreshes the specs.
StorageClient is left out: it builds its URLs from file paths, not from literals.
"""

import ast
import importlib
import re
from pathlib import Path

import pytest

SRC = Path(__file__).resolve().parent.parent / "src/bunny_cdn_sdk"
CLIENTS = {
    "core": ("core", ""),
    "shield": ("shield", "/shield"),
    "partner": ("partner", "/partner"),
    "logs": ("logging", ""),
}
PAGERS = {"_iter_paged", "_iter_pages"}  # helpers that GET the path they are given
# The live API answers with a paginated envelope where the spec says a plain list.
UNTYPED = {"list_storage_zones", "iter_storage_zones", "list_pull_zones"}


def _path(node: ast.expr) -> str:
    """An f-string or literal URL as a spec path: no base URL or query, parameters as {}."""
    parts = node.values if isinstance(node, ast.JoinedStr) else [node]
    text = ""
    for part in parts:
        if isinstance(part, ast.Constant):
            text += part.value
        elif "self.base_url" not in ast.unparse(part):
            text += "{}"
    return text.split("?")[0]


def _fields(call: ast.Call) -> set[str]:
    """The field names of a request body written as a dict literal."""
    body = next((k.value for k in call.keywords if k.arg == "json"), None)
    keys = body.keys if isinstance(body, ast.Dict) else []
    return {k.value for k in keys if isinstance(k, ast.Constant)}


def client_calls(source: str) -> list[tuple[str, str, str | None, set[str]]]:
    """(client method, "METHOD /path/{}", response type name, body fields) per request."""
    calls = []
    cls = next(n for n in ast.parse(source).body if isinstance(n, ast.ClassDef))
    for func in cls.body:
        if not isinstance(func, ast.FunctionDef) or func.name in PAGERS:
            continue
        urls = {
            n.targets[0].id: n.value
            for n in ast.walk(func)
            if isinstance(n, ast.Assign) and isinstance(n.targets[0], ast.Name)
        }
        for node in ast.walk(func):
            if not (isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute)):
                continue
            if node.func.attr in PAGERS:
                method, url = "GET", node.args[0]
                expect = node.args[2] if len(node.args) > 2 else None
            elif node.func.attr in {"_json", "_request"}:
                method, url = node.args[0].value, node.args[1]
                expect = next((k.value for k in node.keywords if k.arg == "expect"), None)
            else:
                continue
            url = urls[url.id] if isinstance(url, ast.Name) else url
            response = expect and ast.unparse(expect)
            calls.append((func.name, f"{method} {_path(url)}", response, _fields(node)))
    return calls


def problems(source: str, operations: dict, prefix: str = "", models: object = None) -> list[str]:
    spec = {re.sub(r"\{[^}]*\}", "{}", op): types for op, types in operations.items()}
    out = []
    for name, call, expect, fields in client_calls(source):
        op = call.replace(" ", f" {prefix}", 1)
        if op not in spec:
            out.append(f"{name}: {op} is not in the spec")
            continue
        request, response = spec[op]
        if expect != response and not (expect is None and name in UNTYPED):
            out.append(f"{name}: {op} expects {expect}, the spec says {response}")
        known = getattr(getattr(models, request or "", None), "__annotations__", fields)
        out += [f"{name}: {op} has no field {f}" for f in sorted(fields - set(known))]
    return out


@pytest.mark.parametrize("module", CLIENTS)
def test_client_requests_match_the_spec(module: str) -> None:
    spec, prefix = CLIENTS[module]
    models = importlib.import_module(f"bunny_cdn_sdk.models.{spec}")
    source = (SRC / f"{module}.py").read_text(encoding="utf-8")
    assert client_calls(source)
    assert problems(source, models.OPERATIONS, prefix, models) == []


def test_problems_reports_missing_and_retyped_operations() -> None:
    source = """
class C:
    def ok(self, id): return self._json("GET", f"{self.base_url}/a/{id}?x={id}", expect=A)
    def gone(self): return self._json("POST", f"{self.base_url}/gone")
    def retyped(self): return self._iter_paged("/b", 5, Old)
    def pdf(self):
        url = f"{self.base_url}/pdf"
        return self._request("GET", url)
"""
    operations = {"GET /a/{id}": (None, "A"), "GET /b": (None, "New"), "GET /pdf": (None, None)}
    assert problems(source, operations) == [
        "gone: POST /gone is not in the spec",
        "retyped: GET /b expects Old, the spec says New",
    ]


def test_problems_reports_unknown_request_fields() -> None:
    class Models:
        class Body:
            __annotations__ = {"Good": str}

    source = """
class C:
    def add(self, x): return self._json("POST", f"{self.base_url}/a", json={"Good": x, "Bad": x})
"""
    operations = {"POST /a": ("Body", None)}
    assert problems(source, operations, models=Models) == ["add: POST /a has no field Bad"]
