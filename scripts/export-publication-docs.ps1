param([string]$SourceDir = "docs/entrega-publicacion-tv", [string]$Filter = '*.md')
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression.FileSystem
Add-Type -AssemblyName System.IO.Compression
$source = (Resolve-Path -LiteralPath $SourceDir).Path
$utf8 = [System.Text.UTF8Encoding]::new($false)
function XmlText([string]$value) { return [System.Security.SecurityElement]::Escape($value) }
foreach ($file in Get-ChildItem -LiteralPath $source -Filter $Filter -File) {
    $work = Join-Path $source ('.docx-work-' + [guid]::NewGuid().ToString('N'))
    $out = Join-Path $source ($file.BaseName + '.docx')
    try {
        New-Item -ItemType Directory -Path (Join-Path $work '_rels'), (Join-Path $work 'word') -Force | Out-Null
        $paras = [System.Collections.Generic.List[string]]::new()
        foreach ($line in [System.IO.File]::ReadAllLines($file.FullName)) {
            $value = $line.Trim()
            if ($value -eq '') { $paras.Add('<w:p/>'); continue }
            $level = 0
            if ($value -match '^(#{1,3})\s+(.+)$') { $level = $Matches[1].Length; $value = $Matches[2] }
            $value = $value -replace '^[-*]\s+', '• ' -replace '^\|', '' -replace '\|$', '' -replace '\|', ' | '
            $value = $value -replace '\[([^\]]+)\]\(([^)]+)\)', '$1 ($2)' -replace '[*_`]', ''
            $size = if ($level -eq 1) { 32 } elseif ($level -eq 2) { 26 } elseif ($level -eq 3) { 23 } else { 21 }
            $bold = if ($level -gt 0) { '<w:b/>' } else { '' }
            $paras.Add('<w:p><w:pPr><w:spacing w:after="120"/></w:pPr><w:r><w:rPr><w:sz w:val="' + $size + '"/>' + $bold + '</w:rPr><w:t xml:space="preserve">' + (XmlText $value) + '</w:t></w:r></w:p>')
        }
        $document = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>' + ($paras -join '') + '<w:sectPr/></w:body></w:document>'
        [System.IO.File]::WriteAllText((Join-Path $work 'word/document.xml'), $document, $utf8)
        [System.IO.File]::WriteAllText((Join-Path $work '[Content_Types].xml'), '<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>', $utf8)
        [System.IO.File]::WriteAllText((Join-Path $work '_rels/.rels'), '<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>', $utf8)
        if (Test-Path -LiteralPath $out) { Remove-Item -LiteralPath $out -Force }
        $archive = [System.IO.Compression.ZipFile]::Open($out, [System.IO.Compression.ZipArchiveMode]::Create)
        try {
            foreach ($part in Get-ChildItem -LiteralPath $work -Recurse -File) {
                $partName = $part.FullName.Substring($work.Length + 1).Replace('\', '/')
                [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($archive, $part.FullName, $partName) | Out-Null
            }
        } finally { $archive.Dispose() }
        Write-Output $out
    } finally {
        if (Test-Path -LiteralPath $work) {
            $full = [System.IO.Path]::GetFullPath($work)
            if ($full.StartsWith($source + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)) { Remove-Item -LiteralPath $full -Recurse -Force }
        }
    }
}
