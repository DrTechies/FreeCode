$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
function Log($m) { Write-Host "[freecode] $m" -ForegroundColor Cyan }
function GoLog($m) { Write-Host "[freecode]: [Go] $m" -ForegroundColor Magenta }
function Add-UserPath($p) {
  $v=[Environment]::GetEnvironmentVariable("Path","User")
  $a=@($v -split ';' | Where-Object { $_ })
  if ($a -notcontains $p) { [Environment]::SetEnvironmentVariable("Path",(($a+$p)-join ';'),"User") }
  if (($env:Path -split ';') -notcontains $p) { $env:Path += ";$p" }
}
$root=Join-Path $env:LOCALAPPDATA "Programs\FreeCode"
$work=Join-Path $env:TEMP ("freecode-"+[guid]::NewGuid().ToString("N"))
$gitRoot=Join-Path $env:LOCALAPPDATA "Programs\Git"
$goRoot=Join-Path $root "toolchain\go"
$gitOwned=$false; $goOwned=$false
New-Item -ItemType Directory -Force -Path $root,$work | Out-Null
try {
  Write-Host "installing requirements for freecode..." -ForegroundColor Yellow
  $bash=@((Join-Path $env:ProgramFiles "Git\bin\bash.exe"),(Join-Path $env:LOCALAPPDATA "Programs\Git\bin\bash.exe")) | Where-Object { Test-Path $_ } | Select-Object -First 1
  if (-not $bash) {
    Log "Downloading Git for Windows (includes Git Bash)..."
    $rel=Invoke-RestMethod "https://api.github.com/repos/git-for-windows/git/releases/latest"
    $asset=$rel.assets | Where-Object { $_.name -match '^Git-.*-64-bit\.exe$' } | Select-Object -First 1
    if (-not $asset) { throw "Official Git for Windows installer not found." }
    $setup=Join-Path $work $asset.name
    Invoke-WebRequest $asset.browser_download_url -OutFile $setup
    if ((Get-AuthenticodeSignature $setup).Status -ne "Valid") { throw "Git installer signature check failed." }
    $setupArgs="/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /DIR=" + '"' + $gitRoot + '"'
    $p=Start-Process -FilePath $setup -ArgumentList $setupArgs -Wait -PassThru
    if ($p.ExitCode -ne 0) { throw "Git installer failed: $($p.ExitCode)" }
    $bash=Join-Path $gitRoot "bin\bash.exe"
    if (-not (Test-Path $bash)) { throw "Git Bash missing after installation." }
    $gitOwned=$true
    Log "Git Bash installed."
  } else { Log "Git Bash already installed; skipping." }

  $goCmd=Get-Command go.exe -ErrorAction SilentlyContinue
  if ($goCmd) { $goExe=$goCmd.Source; Log "Using existing Go compiler." }
  else {
    Log "Downloading official Go compiler..."
    $catalog=Invoke-RestMethod "https://go.dev/dl/?mode=json"
    $stable=$catalog | Where-Object { $_.stable } | Select-Object -First 1
    $file=$stable.files | Where-Object { $_.os -eq "windows" -and $_.arch -eq "amd64" -and $_.kind -eq "archive" } | Select-Object -First 1
    if (-not $file) { throw "Stable Windows Go archive not found." }
    $zip=Join-Path $work $file.filename
    Invoke-WebRequest ("https://go.dev/dl/"+$file.filename) -OutFile $zip
    if ((Get-FileHash $zip -Algorithm SHA256).Hash.ToLowerInvariant() -ne $file.sha256.ToLowerInvariant()) { throw "Go archive SHA256 mismatch." }
    Expand-Archive $zip -DestinationPath $work -Force
    New-Item -ItemType Directory -Force -Path (Split-Path $goRoot) | Out-Null
    if (Test-Path $goRoot) { Remove-Item $goRoot -Recurse -Force }
    Move-Item (Join-Path $work "go") $goRoot
    $goExe=Join-Path $goRoot "bin\go.exe"; $goOwned=$true
  }

  Log "Downloading FreeCode source..."
  $srcZip=Join-Path $work "freecode.zip"
  Invoke-WebRequest "https://github.com/DrTechies/FreeCode/archive/refs/heads/main.zip" -OutFile $srcZip
  $unpack=Join-Path $work "src"
  Expand-Archive $srcZip -DestinationPath $unpack -Force
  $repo=Join-Path ((Get-ChildItem $unpack -Directory | Select-Object -First 1).FullName) "Repo"
  if (-not (Test-Path (Join-Path $repo "go.mod"))) { throw "Repo/go.mod not found in source archive." }

  Get-ChildItem $repo -Force | Where-Object { $_.Name -notin @("install.ps1","install.cmd") } | ForEach-Object {
    $dest=Join-Path $root $_.Name
    Log "Installing $($_.Name)..."
    if ($_.PSIsContainer) { if (Test-Path $dest) { Remove-Item $dest -Recurse -Force }; Copy-Item $_.FullName $dest -Recurse -Force }
    else { Copy-Item $_.FullName $dest -Force }
    Log "Installed $($_.Name)"
  }

  GoLog "Compiling freecode.exe..."
  Push-Location $root
  try {
    $env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
    & $goExe build -trimpath -ldflags "-X main.currentVersion=installer" -o (Join-Path $root "freecode.exe") .
    if ($LASTEXITCODE -ne 0) { throw "Go compilation failed: $LASTEXITCODE" }
  } finally {
    Pop-Location
    Remove-Item Env:GOOS,Env:GOARCH,Env:CGO_ENABLED -ErrorAction SilentlyContinue
  }
  GoLog "Compiled freecode.exe"
  Add-UserPath $root
  Log "Added FreeCode to your user PATH. Open a new CMD or PowerShell window and run freecode."

  Write-Host ""
  Write-Host "[freecode] Clean up?" -ForegroundColor Yellow
  Write-Host "Y: Remove Git Bash and Go compilers installed by this installer."
  Write-Host "n: Keep them."
  Write-Host "c: Choose what to remove."
  $choice=Read-Host "Y / n / c"
  if ($choice -match '^(?i)y$') {
    if ($gitOwned -and (Test-Path $gitRoot)) { Remove-Item $gitRoot -Recurse -Force; Log "Removed installer-managed Git Bash." }
    if ($goOwned -and (Test-Path $goRoot)) { Remove-Item $goRoot -Recurse -Force; Log "Removed installer-managed Go compiler." }
  } elseif ($choice -match '^(?i)c$') {
    if ($gitOwned) { if ((Read-Host "Keep Git Bash? (Y/n)") -notmatch '^(?i)y$') { Remove-Item $gitRoot -Recurse -Force -ErrorAction SilentlyContinue; Log "Removed Git Bash." } }
    else { Log "Git Bash pre-existed; not eligible for cleanup." }
    if ($goOwned) { if ((Read-Host "Keep Go compiler? (Y/n)") -notmatch '^(?i)y$') { Remove-Item $goRoot -Recurse -Force -ErrorAction SilentlyContinue; Log "Removed Go compiler." } }
    else { Log "Go pre-existed; not eligible for cleanup." }
  } else { Log "Keeping dependencies." }
} catch {
  Write-Host "[freecode] Installation failed: $($_.Exception.Message)" -ForegroundColor Red
  exit 1
} finally {
  if (Test-Path $work) { Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue }
}
