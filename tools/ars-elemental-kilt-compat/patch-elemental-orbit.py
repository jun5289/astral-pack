"""Replace Sauce's wildcard constructor selector with the matching overload."""

from io import BytesIO
import hashlib
from pathlib import Path
import sys
from zipfile import ZipFile

if len(sys.argv) != 3:
    raise SystemExit("Usage: python patch-elemental-orbit.py ORIGINAL.jar OUTPUT.jar")
source, output = map(Path, sys.argv[1:])
expected = "9ba4393c98228bb1647e3786c71c30c7eb97574b9e65baba14f34c92f7b86eb9"
if source.resolve() == output.resolve() or hashlib.sha256(source.read_bytes()).hexdigest() != expected:
    raise SystemExit("Use the verified original Ars Elemental JAR and a different output path.")
entry = "com/alexthw/sauce/mixin/EntityOrbitMixin.class"
selector = (
    b"<init>(Lnet/minecraft/world/level/Level;"
    b"Lcom/hollingsworth/arsnouveau/api/spell/SpellResolver;"
    b"Lnet/minecraft/world/entity/Entity;)V"
)


def utf8_constant(value):
    return b"\x01" + len(value).to_bytes(2, "big") + value


with ZipFile(source) as mod:
    sauce_name, = [n for n in mod.namelist() if "sauce" in n and n.endswith(".jar")]
    patched = BytesIO()
    with ZipFile(BytesIO(mod.read(sauce_name))) as sauce, ZipFile(patched, "w") as target:
        for info in sauce.infolist():
            data = sauce.read(info)
            if info.filename == entry:
                wildcard = utf8_constant(b"<init>*")
                if data.count(wildcard) != 1:
                    raise ValueError("Unexpected constructor selector in Sauce")
                data = data.replace(wildcard, utf8_constant(selector))
            target.writestr(info, data)
    with ZipFile(output, "w") as target:
        for info in mod.infolist():
            target.writestr(info, patched.getvalue() if info.filename == sauce_name else mod.read(info))
