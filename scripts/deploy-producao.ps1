#Requires -Version 5.1
<#
.SYNOPSIS
    Compila e publica o Busato Hub na pasta de producao.

.DESCRIPTION
    1. Compila o frontend (npm run build)
    2. Compila o backend (go build)
    3. Encerra busato-hub.exe em execucao
    4. Copia busato-hub.exe e frontend/dist para a pasta de producao
    5. Preserva .env e data/ existentes
    6. Opcionalmente inicia o servidor

.PARAMETER ProdPath
    Pasta de producao. Padrao: D:\Butato_tech\busato_hub

.PARAMETER SkipBuild
    Apenas copia arquivos ja compilados (pula npm/go build).

.PARAMETER NoStart
    Nao inicia o busato-hub.exe ao final.

.PARAMETER SkipNpmInstall
    Pula npm install antes do build do frontend.

.EXAMPLE
    .\scripts\deploy-producao.ps1

.EXAMPLE
    .\scripts\deploy-producao.ps1 -ProdPath "D:\Butato_tech\busato_hub" -NoStart
#>
[CmdletBinding()]
param(
    [string] $ProdPath = 'D:\Butato_tech\busato_hub',
    [switch] $SkipBuild,
    [switch] $NoStart,
    [switch] $SkipNpmInstall
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot '..')
$FrontendDir = Join-Path $RepoRoot 'frontend'
$BackendDir = Join-Path $RepoRoot 'backend'
$DistSource = Join-Path $FrontendDir 'dist'
$ExeSource = Join-Path $BackendDir 'busato-hub.exe'
$EnvExampleSource = Join-Path $BackendDir '.env.example'

function Write-Step([string] $Message) {
    Write-Host ""
    Write-Host "==> $Message" -ForegroundColor Cyan
}

function Stop-BusatoHub {
    $processes = Get-Process -Name 'busato-hub' -ErrorAction SilentlyContinue
    if (-not $processes) {
        Write-Host 'Nenhum busato-hub.exe em execucao.'
        return
    }

    Write-Host "Encerrando $($processes.Count) processo(s) busato-hub..."
    $processes | Stop-Process -Force
    Start-Sleep -Seconds 2
}

function Ensure-Command([string] $Name) {
    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "Comando obrigatorio nao encontrado no PATH: $Name"
    }
}

Write-Step 'Busato Hub - deploy para producao'
Write-Host "Repositorio: $RepoRoot"
Write-Host "Producao:    $ProdPath"

if (-not $SkipBuild) {
    Write-Step 'Compilando frontend'
    Ensure-Command 'npm'
    Push-Location $FrontendDir
    try {
        if (-not $SkipNpmInstall) {
            npm install
        }
        npm run build
    } finally {
        Pop-Location
    }

    if (-not (Test-Path (Join-Path $DistSource 'index.html'))) {
        throw "Build do frontend nao gerou $DistSource\index.html"
    }

    Write-Step 'Compilando backend'
    Ensure-Command 'go'
    Push-Location $BackendDir
    try {
        go build -o busato-hub.exe ./cmd/server
    } finally {
        Pop-Location
    }

    if (-not (Test-Path $ExeSource)) {
        throw "Build do backend nao gerou $ExeSource"
    }
} else {
    Write-Step 'Pulando build (-SkipBuild)'
    if (-not (Test-Path $ExeSource)) {
        throw "Executavel nao encontrado: $ExeSource. Rode sem -SkipBuild."
    }
    if (-not (Test-Path (Join-Path $DistSource 'index.html'))) {
        throw "Frontend dist nao encontrado: $DistSource. Rode sem -SkipBuild."
    }
}

Write-Step 'Preparando pasta de producao'
New-Item -ItemType Directory -Path $ProdPath -Force | Out-Null
New-Item -ItemType Directory -Path (Join-Path $ProdPath 'frontend') -Force | Out-Null
New-Item -ItemType Directory -Path (Join-Path $ProdPath 'data') -Force | Out-Null

$envPath = Join-Path $ProdPath '.env'
$envExamplePath = Join-Path $ProdPath '.env.example'

if (-not (Test-Path $envPath)) {
    if (Test-Path $EnvExampleSource) {
        Copy-Item $EnvExampleSource $envPath
        Write-Host "Criado $envPath a partir de .env.example - configure as credenciais antes de usar."
    } else {
        Write-Warning 'Arquivo .env nao existe em producao e .env.example nao foi encontrado no backend.'
    }
}

Write-Step 'Encerrando instancia anterior'
Stop-BusatoHub

Write-Step 'Copiando arquivos'
Copy-Item $ExeSource (Join-Path $ProdPath 'busato-hub.exe') -Force

$distTarget = Join-Path $ProdPath 'frontend\dist'
if (Test-Path $distTarget) {
    Remove-Item $distTarget -Recurse -Force
}
Copy-Item $DistSource $distTarget -Recurse -Force

if (Test-Path $EnvExampleSource) {
    Copy-Item $EnvExampleSource $envExamplePath -Force
}

$leiaMe = @'
Busato Hub - pacote de producao

Conteudo:
- busato-hub.exe     API + interface web (frontend embutido)
- frontend/dist/     arquivos estaticos da SPA
- data/              banco SQLite de controle (criado/atualizado na 1a execucao)
- .env.example       modelo de configuracao

Como executar:
1. Copie .env.example para .env e configure as credenciais (se ainda nao existir).
2. Execute busato-hub.exe a partir desta pasta.
3. Acesse http://localhost:8080

Requisitos:
- Windows x64
- Acesso ao SQL Server configurado no .env

Atualizacao:
A partir do repositorio de desenvolvimento, execute:
  .\scripts\deploy-producao.ps1
'@
Set-Content -Path (Join-Path $ProdPath 'LEIA-ME.txt') -Value $leiaMe -Encoding UTF8

Write-Step 'Deploy concluido'
Write-Host "Arquivos publicados em: $ProdPath"
Write-Host 'Preservados: .env e data\'

if ((Test-Path $envPath) -and (Test-Path $envExamplePath)) {
    $envKeys = Get-Content $envPath |
        Where-Object { $_ -match '^\s*[^#;\s][^=]*=' } |
        ForEach-Object { ($_ -split '=', 2)[0].Trim() }
    $exampleKeys = Get-Content $envExamplePath |
        Where-Object { $_ -match '^\s*[^#;\s][^=]*=' } |
        ForEach-Object { ($_ -split '=', 2)[0].Trim() }
    $missing = $exampleKeys | Where-Object { $_ -notin $envKeys }
    if ($missing) {
        Write-Warning 'Variaveis novas em .env.example ausentes no .env de producao:'
        $missing | ForEach-Object { Write-Warning "  $_" }
    }
}

if ($NoStart) {
    Write-Host 'Servidor nao iniciado (-NoStart).'
    Write-Host "Para iniciar: cd `"$ProdPath`"; .\busato-hub.exe"
} else {
    Write-Step 'Iniciando servidor'
    Start-Process -FilePath (Join-Path $ProdPath 'busato-hub.exe') -WorkingDirectory $ProdPath
    Write-Host 'Servidor iniciado em http://localhost:8080'
}
