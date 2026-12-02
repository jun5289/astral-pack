"""Move the cost label in the original Grind Enchantments 4.0.0 JAR."""

import hashlib
import sys
from pathlib import Path
from zipfile import ZipFile

original, output = map(Path, sys.argv[1:])
expected_hash = "61dc4e270113e4cc20af3a23ee8b8d2fe7ae8c71fcc3f2ff975f536574365c31"
if hashlib.sha256(original.read_bytes()).hexdigest() != expected_hash:
    raise SystemExit("Expected the original Fabric 1.21.1 JAR from Modrinth.")
if original.resolve() == output.resolve():
    raise SystemExit("Use a separate output file.")

screen = "de/mschae23/grindenchantments/mixin/GrindstoneScreenMixin.class"
with ZipFile(original) as source:
    code = bytearray(source.read(screen))
    # Locate the background top and bottom and the text baseline.
    index, = (
        i for i in range(len(code) - 27)
        if code[i:i + 2] == bytes((16, 67))
        and code[i + 9:i + 11] == bytes((16, 79))
        and code[i + 25:i + 27] == bytes((16, 69))
    )
    for offset in (1, 10, 26):
        code[index + offset] -= 16

    with ZipFile(output, "w") as target:
        for entry in source.infolist():
            data = code if entry.filename == screen else source.read(entry)
            target.writestr(entry, data)
