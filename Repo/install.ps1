$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

function Log([string]$Message) {
    Write-Host "[freecode] $Message" -ForegroundColor Cyan
}
function GoLog([string]$Message) {
    Write-Host "[freecode] [Go] $Message" -ForegroundColor Magenta
}
function Add-UserPath([string]$PathToAdd) {
    $current = [Environment]::GetEnvironmentVariable("Path", "User")
    $entries = @($current -split ';' | Where-Object { $_ })
    if ($entries -notcontains $PathToAdd) {
        [Environment]::SetEnvironmentVariable("Path", (($entries + $PathToAdd) -join ';'), "User")
    }
    if (($env:Path -split ';') -notcontains $PathToAdd) {
        $env:Path = "$env:Path;$PathToAdd"
    }
}
function Find-GitBash {
    $candidates = @(
        (Join-Path $env:ProgramFiles "Git\bin\bash.exe"),
        (Join-Path $env:LOCALAPPDATA "Programs\Git\bin\bash.exe"),
        (Join-Path $env:ProgramFiles "Git\usr\bin\bash.exe")
    )
    $gitCommand = Get-Command git.exe -ErrorAction SilentlyContinue
    if ($gitCommand) {
        $gitDir = Split-Path $gitCommand.Source -Parent
        $candidates += (Join-Path (Split-Path $gitDir -Parent) "bin\bash.exe")
        $candidates += (Join-Path (Split-Path $gitDir -Parent) "usr\bin\bash.exe")
    }
    foreach ($candidate in $candidates) {
        if ($candidate -and (Test-Path -LiteralPath $candidate)) { return $candidate }
    }
    return $null
}

if (-not $env:LOCALAPPDATA -or -not $env:TEMP) {
    throw "This installer must be run from a normal Windows user session."
}
if (-not [Environment]::Is64BitOperatingSystem) {
    throw "FreeCode currently requires 64-bit Windows."
}

$root = Join-Path $env:LOCALAPPDATA "Programs\FreeCode"
$work = Join-Path $env:TEMP ("freecode-" + [guid]::NewGuid().ToString("N"))
$goRoot = Join-Path $root "toolchain\go"
$goOwned = $false
$gitOwned = $false
$gitRoot = Join-Path $env:LOCALAPPDATA "Programs\Git"

New-Item -ItemType Directory -Force -Path $root, $work | Out-Null

try {
    Write-Host "Installing requirements for FreeCode..." -ForegroundColor Yellow

    $bash = Find-GitBash
    if (-not $bash) {
        Log "Downloading the official Git for Windows installer..."
        $release = Invoke-RestMethod -Uri "https://api.github.com/repos/git-for-windows/git/releases/latest" -Headers @{ "User-Agent" = "FreeCode-Installer" }
        $asset = $release.assets | Where-Object { $_.name -match '^Git-.*-64-bit\.exe$' } | Select-Object -First 1
        if (-not $asset) { throw "Could not find the official 64-bit Git for Windows installer." }

        $setup = Join-Path $work $asset.name
        Invoke-WebRequest -Uri $asset.browser_download_url -OutFile $setup -Headers @{ "User-Agent" = "FreeCode-Installer" }
        $signature = Get-AuthenticodeSignature -FilePath $setup
        if ($signature.Status -ne "Valid") {
            throw "The downloaded Git installer does not have a valid Authenticode signature. It was not run."
        }

        Log "Starting Git setup. Complete its installation wizard, then return here."
        Log "The setup is intentionally interactive to avoid the silent-installer exit-code-2 failure."
        $process = Start-Process -FilePath $setup -Wait -PassThru
        $bash = Find-GitBash
        if (-not $bash) {
            throw "Git setup did not install Git Bash (setup exit code: $($process.ExitCode)). Run the Git installer again and ensure Git Bash is selected."
        }
        $gitOwned = $true
        Log "Git Bash is ready."
    } else {
        Log "Git Bash already exists; skipping Git installation."
    }

    $goCommand = Get-Command go.exe -ErrorAction SilentlyContinue
    if ($goCommand) {
        $goExe = $goCommand.Source
        Log "Using existing Go compiler: $goExe"
    } else {
        Log "Downloading the official Go compiler..."
        $catalog = Invoke-RestMethod -Uri "https://go.dev/dl/?mode=json" -Headers @{ "User-Agent" = "FreeCode-Installer" }
        $stable = $catalog | Where-Object { $_.stable } | Select-Object -First 1
        $archive = $stable.files | Where-Object { $_.os -eq "windows" -and $_.arch -eq "amd64" -and $_.kind -eq "archive" } | Select-Object -First 1
        if (-not $archive) { throw "Could not find the stable 64-bit Windows Go archive." }

        $zip = Join-Path $work $archive.filename
        Invoke-WebRequest -Uri ("https://go.dev/dl/" + $archive.filename) -OutFile $zip
        $actualHash = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actualHash -ne $archive.sha256.ToLowerInvariant()) { throw "Go archive SHA-256 verification failed." }

        $extract = Join-Path $work "go-extract"
        Expand-Archive -LiteralPath $zip -DestinationPath $extract -Force
        $stagedGo = Join-Path $extract "go"
        if (-not (Test-Path (Join-Path $stagedGo "bin\go.exe"))) { throw "The downloaded Go archive is missing go.exe." }

        New-Item -ItemType Directory -Force -Path (Split-Path $goRoot -Parent) | Out-Null
        if (Test-Path $goRoot) { Remove-Item -LiteralPath $goRoot -Recurse -Force }
        Move-Item -LiteralPath $stagedGo -Destination $goRoot
        $goExe = Join-Path $goRoot "bin\go.exe"
        $goOwned = $true
    }

    Log "Downloading the latest FreeCode source from main..."
    $sourceZip = Join-Path $work "freecode-source.zip"
    Invoke-WebRequest -Uri "https://github.com/DrTechies/FreeCode/archive/refs/heads/main.zip" -OutFile $sourceZip
    $unpack = Join-Path $work "source"
    Expand-Archive -LiteralPath $sourceZip -DestinationPath $unpack -Force
    $archiveRoot = Get-ChildItem -LiteralPath $unpack -Directory | Select-Object -First 1
    if (-not $archiveRoot) { throw "The GitHub source archive was empty." }
    $repo = Join-Path $archiveRoot.FullName "Repo"
    if (-not (Test-Path (Join-Path $repo "go.mod"))) { throw "The downloaded source does not contain Repo\go.mod." }

    Log "Updating FreeCode application files..."
    Get-ChildItem -LiteralPath $repo -Force | Where-Object { $_.Name -notin @("install.ps1", "install.cmd") } | ForEach-Object {
        $destination = Join-Path $root $_.Name
        if ($_.PSIsContainer) {
            if (Test-Path -LiteralPath $destination) { Remove-Item -LiteralPath $destination -Recurse -Force }
            Copy-Item -LiteralPath $_.FullName -Destination $destination -Recurse -Force
        } else {
            Copy-Item -LiteralPath $_.FullName -Destination $destination -Force
        }
    }

    GoLog "Compiling FreeCode for Windows x64..."
    Push-Location $root
    try {
        $oldGoos = $env:GOOS
        $oldGoarch = $env:GOARCH
        $oldCgo = $env:CGO_ENABLED
        $env:GOOS = "windows"
        $env:GOARCH = "amd64"
        $env:CGO_ENABLED = "0"
        & $goExe build -trimpath -ldflags "-X main.currentVersion=installer" -o (Join-Path $root "freecode.exe") .
        if ($LASTEXITCODE -ne 0) { throw "Go compilation failed with exit code $LASTEXITCODE." }
    } finally {
        Pop-Location
        if ($null -eq $oldGoos) { Remove-Item Env:GOOS -ErrorAction SilentlyContinue } else { $env:GOOS = $oldGoos }
        if ($null -eq $oldGoarch) { Remove-Item Env:GOARCH -ErrorAction SilentlyContinue } else { $env:GOARCH = $oldGoarch }
        if ($null -eq $oldCgo) { Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue } else { $env:CGO_ENABLED = $oldCgo }
    }

    if (-not (Test-Path (Join-Path $root "freecode.exe"))) { throw "Build completed without creating freecode.exe." }
    Add-UserPath $root
    Log "FreeCode installed and added to your user PATH."
    Log "Open a NEW CMD or PowerShell window and run: freecode"
    Write-Host ""
    Write-Host "Dependencies are kept installed. You can remove Git or Go later through Windows Settings." -ForegroundColor Yellow
}
catch {
    Write-Host ""
    Write-Host "[freecode] Installation failed: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}
finally {
    if (Test-Path -LiteralPath $work) {
        Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
    }
}
