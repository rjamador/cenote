# Finds Cenote on Windows and runs "cenote uninstall", which does all the work and
# needs no network. This is only for when the terminal does not find it:
#
#   irm https://raw.githubusercontent.com/rjamador/cenote/main/uninstall.ps1 | iex
$cenote = @(
  $(if ($env:CENOTE_INSTALL_DIR) { "$env:CENOTE_INSTALL_DIR\cenote.exe" } else { "$env:LOCALAPPDATA\Programs\cenote\cenote.exe" })
  (Get-Command cenote -ErrorAction SilentlyContinue).Source
  "$env:USERPROFILE\go\bin\cenote.exe"
) | Where-Object { $_ -and (Test-Path $_) } | Select-Object -First 1
if ($cenote) { & $cenote uninstall @args } else { Write-Error 'cenote: the program was not found' }
