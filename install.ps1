# Installs Cenote on Windows, or updates it:
#
#   irm https://raw.githubusercontent.com/rjamador/cenote/main/install.ps1 | iex
#
# Optional variables: CENOTE_VERSION (such as v0.1.0; the latest by default),
# CENOTE_INSTALL_DIR, and CENOTE_URL (where the files of the release are, for tests).
& {
  $ErrorActionPreference = 'Stop'
  $arch = if ('ARM64' -in $env:PROCESSOR_ARCHITECTURE, $env:PROCESSOR_ARCHITEW6432) { 'arm64' } else { 'amd64' }
  $releases = 'https://github.com/rjamador/cenote/releases'
  $url = if ($env:CENOTE_URL) { $env:CENOTE_URL }
    elseif ($env:CENOTE_VERSION) { "$releases/download/$env:CENOTE_VERSION" }
    else { "$releases/latest/download" }
  $file = "cenote_windows_$arch.tar.gz"
  $dir = if ($env:CENOTE_INSTALL_DIR) { $env:CENOTE_INSTALL_DIR } else { "$env:LOCALAPPDATA\Programs\cenote" }

  $tmp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    # Windows brings its own curl and tar since 2018.
    $system = "$env:SystemRoot\System32"
    Write-Host "Downloading $file"
    foreach ($name in $file, 'checksums.txt') {
      & "$system\curl.exe" -fsSL -o "$tmp\$name" "$url/$name"
      if ($LASTEXITCODE) { throw "cenote: could not download $url/$name" }
    }
    $line = Get-Content "$tmp\checksums.txt" | Where-Object { $_.EndsWith($file) }
    $sum = (Get-FileHash "$tmp\$file" -Algorithm SHA256).Hash
    if (-not $line -or $line.Split(' ')[0] -ne $sum) {
      throw "cenote: $file is damaged: its checksum is not the expected one"
    }
    & "$system\tar.exe" -xzf "$tmp\$file" -C $tmp cenote.exe
    if ($LASTEXITCODE) { throw "cenote: could not open $file" }

    New-Item -ItemType Directory -Force $dir | Out-Null
    $program = "$dir\cenote.exe"
    # Windows does not let a running program be replaced, but it can be renamed.
    Remove-Item "$dir\*.old" -ErrorAction SilentlyContinue
    if (Test-Path $program) { Move-Item $program "$program.$([Guid]::NewGuid()).old" }
    Move-Item "$tmp\cenote.exe" $program
    Write-Host "Installed $(& $program version) in $dir"
  } finally {
    Remove-Item -Recurse -Force $tmp
  }

  # Read without expanding the variables in it, so that they are kept.
  $path = (Get-Item HKCU:\Environment).GetValue('Path', '', 'DoNotExpandEnvironmentNames')
  if ($dir -notin $path.Split(';')) {
    $new = (@($path.Split(';') | Where-Object { $_ }) + $dir) -join ';'
    Set-ItemProperty HKCU:\Environment Path $new -Type ExpandString
    # Changing any variable this way tells the other programs to read them again.
    [Environment]::SetEnvironmentVariable('CENOTE_INSTALLING', $null, 'User')
    Write-Host "Added $dir to your PATH"
  }
  if ($dir -notin $env:Path.Split(';')) { $env:Path += ";$dir" }
  Write-Host 'Next: cenote setup'
}
