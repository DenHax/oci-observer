#!/usr/bin/env python3
"""Extract Go structs, methods, fields, and relations from backend/internal/**/*.go"""

import re
import json
import os
from pathlib import Path

BACKEND_ROOT = Path(__file__).parent.parent.parent.parent / "backend" / "internal"

IGNORED_PATTERNS = [
    r"_test\.go$",
    r"mock",
]

IGNORED_STRUCTS = {
    "mockClient", "testError", "mockRegistryClient",
}

# Struct: type XXX struct { ... }
STRUCT_RE = re.compile(r"type\s+(\w+)\s+struct\s*\{([^}]*)\}", re.MULTILINE | re.DOTALL)
# Interface: type XXX interface { ... }
INTERFACE_RE = re.compile(r"type\s+(\w+)\s+interface\s*\{([^}]*)\}", re.MULTILINE | re.DOTALL)
# Method: func (r *XXX) MethodName(args) ReturnType
METHOD_RE = re.compile(r"func\s+\((\w+)\s+\*?(\w+)\)\s+(\w+)\s*\(([^)]*)\)\s*([^\{]*)", re.MULTILINE | re.DOTALL)
# Embedded struct (field without name): just the type name
EMBEDDED_RE = re.compile(r"^\s+([A-Z]\w+)\s*$", re.MULTILINE)
# Named field: name Type
FIELD_RE = re.compile(r"^\s+(\w+)\s+(\S+)", re.MULTILINE)
# Field with json tag
FIELD_TAG_RE = re.compile(r"^\s+(\w+)\s+\S+\s+`([^`]*)`", re.MULTILINE)


def parse_fields(block: str) -> list:
    """Parse struct fields from a struct body block."""
    fields = []
    for line in block.strip().split("\n"):
        line = line.strip()
        if not line or line.startswith("//"):
            continue
        # Skip embedded (just type name)
        if re.match(r"^[A-Z]\w+$", line):
            fields.append({"name": None, "type": line, "embedded": True, "tag": ""})
            continue
        m = re.match(r"^(\w+)\s+(\S+)(?:\s+`([^`]*)`)?", line)
        if m:
            fields.append({
                "name": m.group(1),
                "type": m.group(2),
                "embedded": False,
                "tag": m.group(3) or "",
            })
    return fields


def extract_file(filepath: Path, all_structs: dict, all_methods: dict):
    """Extract structs and methods from a single Go file."""
    try:
        content = filepath.read_text(encoding="utf-8")
    except Exception:
        return

    package = filepath.parent.name
    rel_path = str(filepath.relative_to(BACKEND_ROOT.parent.parent))

    # Structs
    for m in STRUCT_RE.finditer(content):
        name = m.group(1)
        if name in IGNORED_STRUCTS:
            continue
        body = m.group(2)
        fields = parse_fields(body)
        all_structs[name] = {
            "name": name,
            "package": package,
            "type": "struct",
            "fields": fields,
            "source": rel_path,
        }

    # Interfaces
    for m in INTERFACE_RE.finditer(content):
        name = m.group(1)
        body = m.group(2)
        # Extract method names from interface body
        iface_methods = []
        for line in body.strip().split("\n"):
            line = line.strip()
            if line and not line.startswith("//"):
                # Method signature in interface
                mm = re.match(r"^(\w+)\s*\(", line)
                if mm:
                    iface_methods.append(mm.group(1))
        all_structs[name] = {
            "name": name,
            "package": package,
            "type": "interface",
            "methods": iface_methods,
            "source": rel_path,
        }

    # Methods
    for m in METHOD_RE.finditer(content):
        receiver_var = m.group(1)
        receiver_type = m.group(2)
        method_name = m.group(3)
        params_raw = m.group(4).strip()
        returns_raw = m.group(5).strip()

        if receiver_type in IGNORED_STRUCTS:
            continue

        params = []
        for p in params_raw.split(","):
            p = p.strip()
            if p:
                # Split last word as type
                parts = p.rsplit(None, 1)
                if len(parts) == 2:
                    params.append({"name": parts[0], "type": parts[1]})
                else:
                    params.append({"name": "", "type": p})

        returns = []
        if returns_raw:
            # Handle multi-return: (Type1, Type2) or just Type
            returns_clean = returns_raw.strip().strip("()")
            for r in returns_clean.split(","):
                r = r.strip()
                if r:
                    returns.append(r)

        if receiver_type not in all_methods:
            all_methods[receiver_type] = []
        all_methods[receiver_type].append({
            "name": method_name,
            "params": params,
            "returns": returns,
            "receiver": receiver_type,
            "source": rel_path,
        })


def detect_relations(all_structs: dict) -> list:
    """Detect relations between structs (embedding = composition, interface impl = dependency)."""
    relations = []
    for name, info in all_structs.items():
        if info["type"] == "struct":
            for f in info.get("fields", []):
                if f.get("embedded") and f["type"] in all_structs:
                    relations.append({
                        "from": name,
                        "to": f["type"],
                        "type": "composition",
                        "description": f"{name} embeds {f['type']}",
                    })
                elif not f.get("embedded") and f["type"] in all_structs:
                    relations.append({
                        "from": name,
                        "to": f["type"],
                        "type": "dependency",
                        "description": f"{name} contains field of type {f['type']}",
                    })
        elif info["type"] == "interface":
            # Find structs that implement this interface
            iface_methods = set(info.get("methods", []))
            for sname, sinfo in all_structs.items():
                if sinfo["type"] != "struct" or sname == name:
                    continue
                s_methods = set(m["name"] for m in all_methods.get(sname, []))
                if iface_methods and iface_methods.issubset(s_methods):
                    relations.append({
                        "from": sname,
                        "to": name,
                        "type": "implementation",
                        "description": f"{sname} implements {name}",
                    })
    return relations


def main():
    all_structs = {}
    all_methods = {}

    for go_file in BACKEND_ROOT.rglob("*.go"):
        # Skip test files
        if any(re.search(p, str(go_file)) for p in IGNORED_PATTERNS):
            continue
        extract_file(go_file, all_structs, all_methods)

    relations = detect_relations(all_structs)

    result = {
        "structs": list(all_structs.values()),
        "methods": {k: v for k, v in all_methods.items()},
        "relations": relations,
        "summary": {
            "total_structs": sum(1 for s in all_structs.values() if s["type"] == "struct"),
            "total_interfaces": sum(1 for s in all_structs.values() if s["type"] == "interface"),
            "total_methods": sum(len(v) for v in all_methods.values()),
            "total_relations": len(relations),
        },
    }

    output_path = Path(__file__).parent / "refs.json"
    output_path.write_text(json.dumps(result, indent=2, ensure_ascii=False), encoding="utf-8")
    print(f"Extracted: {result['summary']}")
    print(f"Saved to {output_path}")


if __name__ == "__main__":
    main()
