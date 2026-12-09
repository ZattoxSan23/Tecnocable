"""Apply the age-rating selector to an existing admin main.tsx safely."""
from pathlib import Path
import shutil
import sys
from datetime import datetime, timezone

target = Path(sys.argv[1]).resolve()
source = target.read_text(encoding="utf-8")
old_input = '<input value={age} onChange={(e) => setAge(e.target.value)} />'
old_label = '<Field label="Clasificación">'
if source.count(old_input) != 3 or source.count(old_label) != 3:
    raise SystemExit("El formulario cambió; no se aplicó el parche (se esperaban 3 campos).")
new_input = '''<select value={age} onChange={(e) => setAge(e.target.value)}>
            <option value="UNRATED">Sin clasificar</option>
            <option value="ATP">Todo público (ATP)</option>
            <option value="7+">7+</option>
            <option value="13+">13+</option>
            <option value="16+">16+</option>
            <option value="18+">18+</option>
          </select>'''
updated = source.replace(old_input, new_input).replace(
    old_label,
    '<Field label="Clasificación por edades" hint="18+ indica la edad recomendada; la casilla de contenido adulto controla el PIN.">',
)
backup = target.with_name(target.name + ".backup-" + datetime.now(timezone.utc).strftime("%Y%m%d%H%M%S"))
shutil.copy2(target, backup)
target.write_text(updated, encoding="utf-8")
print(f"Actualizados 3 formularios. Respaldo: {backup}")
