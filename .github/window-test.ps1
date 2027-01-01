# Opens the real window, clicks its buttons and takes pictures of it.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type @'
using System; using System.Runtime.InteropServices; using System.Text;
public static class Win {
  public struct Rect { public int L, T, R, B; }
  public delegate bool Each(IntPtr w, IntPtr p);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr FindWindow(string c, string t);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr w, out Rect r);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr w, uint m, IntPtr a, IntPtr b);
  [DllImport("user32.dll")] public static extern bool EnumWindows(Each e, IntPtr p);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr w);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr w, out uint p);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetClassName(IntPtr w, StringBuilder s, int n);
  public static IntPtr Dialog(uint process) {
    IntPtr found = IntPtr.Zero;
    EnumWindows((w, p) => { uint id; GetWindowThreadProcessId(w, out id); var s = new StringBuilder(64); GetClassName(w, s, 64);
      if (id == process && IsWindowVisible(w) && s.ToString() == "#32770") { found = w; return false; } return true; }, IntPtr.Zero);
    return found;
  }
}
'@
New-Item -ItemType Directory -Force pictures | Out-Null
$exe = (Resolve-Path exe/ImperialRaidersUpdater.exe).Path
$game = 'D:\Pretend games\World of Warcraft'
$toc = "$game\_retail_\Interface\AddOns\ImperialRaidersEPGP\ImperialRaidersEPGP.toc"
$key = 'HKLM:\SOFTWARE\WOW6432Node\Blizzard Entertainment\World of Warcraft'

function Check($ok, $what) { if (-not $ok) { Picture 'failed'; throw "FAILED: $what" }; "OK: $what" }
function Wait($test) { foreach ($i in 1..60) { if (& $test) { return $true }; Start-Sleep -Milliseconds 250 }; $false }
function Picture($name) {
  $r = New-Object Win+Rect
  if (-not [Win]::GetWindowRect($script:window, [ref]$r)) { return }
  $picture = New-Object Drawing.Bitmap ($r.R - $r.L), ($r.B - $r.T)
  [Drawing.Graphics]::FromImage($picture).CopyFromScreen($r.L, $r.T, 0, 0, $picture.Size)
  $picture.Save("$pwd\pictures\$name.png")
}
function Click($x, $y) {
  $at = [IntPtr](($y -shl 16) -bor $x)
  foreach ($m in 0x200, 0x201, 0x202) { [Win]::PostMessage($script:window, $m, [IntPtr]::Zero, $at) | Out-Null }
}
function Open {
  $script:process = Start-Process $exe -PassThru
  $script:window = [IntPtr]::Zero
  $ok = Wait { $script:window = [Win]::FindWindow('ImperialRaidersUpdater', [NullString]::Value); $script:window -ne [IntPtr]::Zero }
  Check ($ok -and -not $process.HasExited) 'the window opens'
}

Remove-Item -Recurse -Force $key, "$env:APPDATA\ImperialRaidersUpdater" -ErrorAction SilentlyContinue
Open
Start-Sleep 2
Picture '1-folder'
Click 461 289 # Choose folder
Check (Wait { [Win]::Dialog($process.Id) -ne [IntPtr]::Zero }) 'Choose folder opens the folder dialog'
Start-Sleep 1
[Win]::PostMessage([Win]::Dialog($process.Id), 0x10, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null
Check (Wait { [Win]::Dialog($process.Id) -eq [IntPtr]::Zero }) 'the dialog can be cancelled'
Check (-not $process.HasExited) 'the window is still there'
Click 299 289 # Close
Check $process.WaitForExit(8000) 'Close closes it'

New-Item -Force $key | Out-Null
Set-ItemProperty $key InstallPath "$game\_retail_\"
(Get-Content $toc) -replace '^## Version:.*', '## Version: 0.1.0' | Set-Content $toc
$held = [IO.File]::Open($toc, 'Open', 'Read', 'Read')
Open
Start-Sleep 5
Picture '2-in-use'
Check ((Select-String $toc -Pattern '0\.1\.0').Count -eq 1) 'nothing changed while in use'
$held.Close()
Click 461 289 # Try again
Check (Wait { -not (Select-String $toc -Pattern '^## Version: 0\.1\.0' -ErrorAction SilentlyContinue) -and (Test-Path $toc) }) 'Try again updates'
Start-Sleep 1
Picture '3-updated'
[Win]::PostMessage($window, 0x100, [IntPtr]0x0D, [IntPtr]::Zero) | Out-Null
Check $process.WaitForExit(8000) 'Enter closes it'
