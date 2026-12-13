# TASK-163 A1 — Protected NTFS test deployment

Команды выполняет Owner на тестовом Windows-узле. Нужна 64-разрядная
Windows PowerShell от администратора. Используется новая стандартная
локальная учётная запись. Пароль вводится локально и в чат не передаётся.
Команды создают только эту учётную запись и каталог fixture. Учётные записи,
службы, firewall и системные политики действующего deployment не меняются.

## 1. Подготовка в elevated Windows PowerShell

Бинарники берутся из сохранённого теста. Проверка SHA-256 связывает запуск
с ранее собранными stock TASK-162 и A1 observer. При отсутствии артефактов
нужна повторная сборка из exact Git subjects, указанных в записи задачи.

```powershell
$ErrorActionPreference = 'Stop'
$principal = [Security.Principal.WindowsPrincipal]::new([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not [Environment]::Is64BitProcess -or -not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'Run this block in elevated 64-bit Windows PowerShell.'
}
$name = 'UwpTask163A1'
$root = Join-Path $env:ProgramData 'UwpTask163A1'
$source = 'C:\Users\dsdred\AppData\Local\Temp\uwp-task163-win-proof-m076z71m'
$stockSource = Join-Path $source 'fixture\control-service.exe'
$observerSource = Join-Path $source 'observer.exe'
if ((Get-FileHash -LiteralPath $stockSource).Hash -ne '2696CBC749340BA8167906E28D5A0E33005B3CC83096C93112F4B749C84DC134') { throw 'Stock binary mismatch.' }
if ((Get-FileHash -LiteralPath $observerSource).Hash -ne 'F37DA8BAB0A96D7A700985355F49861C1B42924B8469255489106C4377CD75B5') { throw 'Observer mismatch.' }
if ((Test-Path -LiteralPath $root) -or (Get-LocalUser -Name $name -ErrorAction SilentlyContinue)) {
    throw 'A path or local account with the fixture name already exists. Inspect it before retrying.'
}
if ([IO.DriveInfo]::new([IO.Path]::GetPathRoot($root)).DriveFormat -ne 'NTFS') { throw 'The fixture requires local NTFS.' }
$parent = Get-Item -LiteralPath (Split-Path -Parent $root) -Force
if ($parent.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'The fixture parent is a reparse point.' }
$password = Read-Host 'Password for the disposable standard service account' -AsSecureString
$account = New-LocalUser -Name $name -Password $password -Description 'Disposable UWP TASK-163 A1 native Windows fixture'
$users = Get-LocalGroup -SID 'S-1-5-32-545'
if (-not (Get-LocalGroupMember -Group $users.Name | Where-Object SID -EQ $account.SID)) {
    Add-LocalGroupMember -Group $users.Name -Member $account
}
$adminSid = [Security.Principal.SecurityIdentifier]::new('S-1-5-32-544')
$systemSid = [Security.Principal.SecurityIdentifier]::new('S-1-5-18')
$serviceSid = $account.SID
$inherit = [Security.AccessControl.InheritanceFlags]'ContainerInherit, ObjectInherit'
$none = [Security.AccessControl.InheritanceFlags]::None
$plain = [Security.AccessControl.PropagationFlags]::None
$allow = [Security.AccessControl.AccessControlType]::Allow
function Set-FixtureAcl {
    param([string]$Path, [Security.AccessControl.FileSystemRights]$Rights, [switch]$Directory, [switch]$JournalParent)
    $item = Get-Item -LiteralPath $Path -Force
    if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Reparse point: $Path" }
    if ($Directory) {
        $acl = [Security.AccessControl.DirectorySecurity]::new()
        $adminInheritance = $inherit
    } else {
        $acl = [Security.AccessControl.FileSecurity]::new()
        $adminInheritance = $none
    }
    $acl.SetOwner($adminSid)
    $acl.SetAccessRuleProtection($true, $false)
    foreach ($sid in @($adminSid, $systemSid)) {
        $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new(
            $sid, 'FullControl', $adminInheritance, $plain, $allow))
    }
    $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new(
        $serviceSid, $Rights, $none, $plain, $allow))
    if ($JournalParent) {
        $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new(
            $serviceSid, 'Modify', 'ObjectInherit', 'InheritOnly', $allow))
    }
    Set-Acl -LiteralPath $Path -AclObject $acl
}

$null = New-Item -ItemType Directory -Path $root
Set-FixtureAcl -Path $root -Rights ReadAndExecute -Directory
$utf8 = [Text.UTF8Encoding]::new($false)
$marker = Join-Path $root 'owner-fixture.sid'
[IO.File]::WriteAllText($marker, $serviceSid.Value, $utf8)
Set-FixtureAcl -Path $marker -Rights Read
$state = Join-Path $root 'state'
$contain = Join-Path $root 'containment'
$secrets = Join-Path $root 'secrets'
foreach ($path in @($state, $contain, $secrets)) { $null = New-Item -ItemType Directory -Path $path }
Set-FixtureAcl -Path $state -Rights 'ReadAndExecute, CreateFiles' -Directory -JournalParent
Set-FixtureAcl -Path $contain -Rights ReadAndExecute -Directory
Set-FixtureAcl -Path $secrets -Rights ReadAndExecute -Directory
$stock = Join-Path $root 'stock.exe'
$observer = Join-Path $root 'observer.exe'
Copy-Item -LiteralPath $stockSource -Destination $stock
Copy-Item -LiteralPath $observerSource -Destination $observer
Set-FixtureAcl -Path $stock -Rights ReadAndExecute
Set-FixtureAcl -Path $observer -Rights ReadAndExecute

$env:UWP_STORAGE_PATH = Join-Path $state 'control.sqlite'
$env:UWP_RUNTIME_CONTAINMENT_DESCRIPTOR = Join-Path $root 'containment.json'
$env:UWP_HTTP_HOST = '127.0.0.1'
$env:UWP_HTTP_PORT = '18163'
$env:UWP_OPERATOR_ORIGIN = 'http://127.0.0.1:18163'
& $stock --init-storage
if ($LASTEXITCODE -ne 0) { throw 'Stock storage initialization failed.' }
Set-FixtureAcl -Path $env:UWP_STORAGE_PATH -Rights 'Read, Write, Synchronize'
& $stock operator init
if ($LASTEXITCODE -ne 0) { throw 'Stock operator initialization failed.' }

$descriptor = & $stock runtime-containment init $contain
if ($LASTEXITCODE -ne 0) { throw 'Stock containment provisioning failed.' }
$null = ($descriptor -join [Environment]::NewLine) | ConvertFrom-Json
[IO.File]::WriteAllLines($env:UWP_RUNTIME_CONTAINMENT_DESCRIPTOR, [string[]]$descriptor, $utf8)
Set-FixtureAcl -Path $env:UWP_RUNTIME_CONTAINMENT_DESCRIPTOR -Rights Read
foreach ($child in (Get-ChildItem -LiteralPath $contain -Force -Recurse)) {
    if ($child.PSIsContainer) { Set-FixtureAcl -Path $child.FullName -Rights ReadAndExecute -Directory }
    else { Set-FixtureAcl -Path $child.FullName -Rights 'Read, Write, Synchronize' }
}
$observation = & $observer runtime-storage observe
if ($LASTEXITCODE -ne 0) { throw 'Pre-start observation failed.' }
$null = ($observation -join [Environment]::NewLine) | ConvertFrom-Json
$expectation = Join-Path $root 'storage-identity.json'
[IO.File]::WriteAllLines($expectation, [string[]]$observation, $utf8)
Set-FixtureAcl -Path $expectation -Rights Read
Write-Output "Fixture path: $root"

# Start a terminal under the standard account. Keep this Owner terminal open.
$credential = [Management.Automation.PSCredential]::new("$env:COMPUTERNAME\$name", $password)
Start-Process -FilePath "$PSHOME\powershell.exe" -Credential $credential -LoadUserProfile -WorkingDirectory $env:SystemRoot
```

Сохранённое ожидание относится к файлу, созданному на глазах администратора
точным stock binary. Первая observation произвольной старой базы не
устанавливает доверенную историю. Перед загрузкой профиля пользователя
PowerShell может потребовать, чтобы уже существующая служба Secondary Logon
была доступна. При отказе используйте обычный вход в стандартную учётную
запись; команда не меняет конфигурацию службы.

## 2. Проверка эффективных разрешений под `UwpTask163A1`

Этот блок выполняется в новом стандартном PowerShell при остановленном
Control Service. Он пробует реальные операции над одноразовой базой.
Успешное запрещённое действие прекращает проверку. Sharing violation
и конфликт существующего пути не считаются доказательством отказа по ACL.

```powershell
$ErrorActionPreference = 'Stop'
$root = Join-Path $env:ProgramData 'UwpTask163A1'
$state = Join-Path $root 'state'
$db = Join-Path $state 'control.sqlite'
$descriptor = Join-Path $root 'containment.json'
$expectation = Join-Path $root 'storage-identity.json'
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($identity)
if ($identity.User.Value -ne [IO.File]::ReadAllText((Join-Path $root 'owner-fixture.sid')) -or
    $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'Use the actual non-administrator service identity.'
}
function Assert-AccessDenied {
    param([string]$Operation, [scriptblock]$Action)
    try { & $Action } catch {
        $errorValue = $_.Exception
        while ($errorValue.InnerException) { $errorValue = $errorValue.InnerException }
        if (($errorValue.HResult -band 0xffff) -ne 5) { throw }
        Write-Output "Access denied as required: $Operation"
        return
    }
    throw "Protected operation succeeded: $Operation"
}
Set-Location -LiteralPath $env:SystemRoot
[Environment]::CurrentDirectory = $env:SystemRoot
$dbHandle = [IO.File]::Open($db, 'Open', 'ReadWrite', 'None')
$dbHandle.Dispose()
$marker = Join-Path $state ('journal-permission-probe-' + [Guid]::NewGuid().ToString('N'))
[IO.File]::WriteAllText($marker, 'ACL probe')
[IO.File]::Delete($marker)
$swap = $marker + '.sqlite'
[IO.File]::WriteAllBytes($swap, [IO.File]::ReadAllBytes($db))
[IO.File]::Move($swap, $swap + '.rename-control')
[IO.File]::Move($swap + '.rename-control', $swap)
try {
    Assert-AccessDenied 'rename database' { [IO.File]::Move($db, $db + '.moved') }
    Assert-AccessDenied 'replace database file' { [IO.File]::Replace($swap, $db, $null) }
    Assert-AccessDenied 'delete database' { [IO.File]::Delete($db) }
    Assert-AccessDenied 'rename state directory' { [IO.Directory]::Move($state, $state + '.moved') }
    Assert-AccessDenied 'rename deployment root' { [IO.Directory]::Move($root, $root + '.moved') }
    foreach ($path in @($descriptor, $expectation)) {
        Assert-AccessDenied "open trusted configuration for write: $path" {
            [IO.File]::Open($path, 'Open', 'Write', 'None').Dispose()
        }
    }
} finally {
    if ([IO.File]::Exists($swap)) { [IO.File]::Delete($swap) }
}
$env:UWP_STORAGE_PATH = $db
$env:UWP_RUNTIME_CONTAINMENT_DESCRIPTOR = $descriptor
$before = (Get-FileHash -LiteralPath $db).Hash
$observer = Join-Path $root 'observer.exe'
$actual = & $observer runtime-storage observe
if ($LASTEXITCODE -ne 0) { throw 'Observer failed under the service identity.' }
$expected = Get-Content -LiteralPath $expectation -Raw | ConvertFrom-Json
$observed = ($actual -join [Environment]::NewLine) | ConvertFrom-Json
foreach ($field in @('Domain','Deployment','ExecutionScope','Root','RootIdentity','Name','FileIdentity')) {
    if ($expected.$field -cne $observed.$field) { throw "Physical identity mismatch: $field" }
}
if ((Get-FileHash -LiteralPath $db).Hash -ne $before) { throw 'Observation changed the database.' }
'Native service ACL and identity preflight passed.'
```

Перед продолжением передайте путь к fixture и результат preflight. Проверка
выше подтверждает права на создание и удаление файлов в каталоге.
Фактические SQLite journal и транзакции проверяются отдельным запуском
stock binary. Продолжение включает WSS text/binary, Ctrl+Break и hard kill
точного процесса, повторное открытие, observer и отрицательные alias/reparse
сценарии. Права записи SQLite допускают запись байтов исходного файла;
проверки удаления и замены устанавливают защиту имени и физического файла.

## 3. Очистка после handoff и проверки

Завершите тестовые процессы и выйдите из профиля `UwpTask163A1`. В elevated
окне Owner проверьте SID и точный путь. Удаление выполняется для созданной
учётной записи, её отдельного профиля и одного каталога fixture.

```powershell
$ErrorActionPreference = 'Stop'
$name = 'UwpTask163A1'
$root = Join-Path $env:ProgramData 'UwpTask163A1'
$resolved = (Resolve-Path -LiteralPath $root).ProviderPath
if ($resolved -ine [IO.Path]::GetFullPath($root)) { throw 'Fixture path mismatch.' }
$account = Get-LocalUser -Name $name
$marker = [IO.File]::ReadAllText((Join-Path $resolved 'owner-fixture.sid'))
if ($marker -ne $account.SID.Value) { throw 'Fixture account SID mismatch.' }
$profile = Get-CimInstance Win32_UserProfile | Where-Object SID -EQ $marker
if ($profile -and ($profile.Loaded -or $profile.Special)) { throw 'Sign out of the disposable profile first.' }
$directoryQueue = [Collections.Generic.Queue[string]]::new()
$directoryQueue.Enqueue($resolved)
while ($directoryQueue.Count) {
    $directory = $directoryQueue.Dequeue()
    if ((Get-Item -LiteralPath $directory -Force).Attributes -band [IO.FileAttributes]::ReparsePoint) {
        throw "Remove this test reparse point explicitly first: $directory"
    }
    foreach ($entry in (Get-ChildItem -LiteralPath $directory -Force)) {
        if ($entry.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Remove this test reparse point explicitly first: $($entry.FullName)" }
        if ($entry.PSIsContainer) { $directoryQueue.Enqueue($entry.FullName) }
    }
}
Remove-Item -LiteralPath $resolved -Recurse -Force
if ($profile) { $profile | Remove-CimInstance }
Remove-LocalUser -SID $account.SID
```

Источники для запуска под другой учётной записью и NTFS access checks.
[CreateProcessAsUserW](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-createprocessasuserw)
· [New-LocalUser](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.localaccounts/new-localuser)
· [File security and access rights](https://learn.microsoft.com/en-us/windows/win32/fileio/file-security-and-access-rights)

