$ErrorActionPreference = 'Stop'
$toolsDir = Split-Path -Parent $MyInvocation.MyCommand.Definition

$packageArgs = @{
  packageName  = $env:ChocolateyPackageName
  fileFullPath = Join-Path $toolsDir 'RigUpgradeScanner.exe'
  url64bit     = 'https://github.com/ignaciorevuelta/rigupgrade-scanner/releases/download/v1.0.0/RigUpgradeScanner.exe'
  checksum64   = 'EDBD678860E7FF9EDD49B25CC25940157FF1B79E199993C0867ED69C9EF5816E'
  checksumType64 = 'sha256'
}
Get-ChocolateyWebFile @packageArgs
