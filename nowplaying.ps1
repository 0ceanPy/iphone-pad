$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$asTask = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {
    $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and
    $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1'
} | Select-Object -First 1
function Wait-Result($operation, [type]$type) {
    $asTask.MakeGenericMethod($type).Invoke($null,@($operation)).GetAwaiter().GetResult()
}
$managerType = [Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager,Windows.Media.Control,ContentType=WindowsRuntime]
$manager = Wait-Result ($managerType::RequestAsync()) $managerType
$session = $manager.GetCurrentSession()
if (!$session) { Write-Output '{}'; exit }
$timeline = $session.GetTimelineProperties()
$play = $session.GetPlaybackInfo()
$playing = $play.PlaybackStatus.ToString() -eq 'Playing'
$end = $timeline.EndTime.TotalSeconds
$pos = $timeline.Position.TotalSeconds
if ($playing) {
    $rate = if ($null -eq $play.PlaybackRate) { 1.0 } else { [double]$play.PlaybackRate }
    $pos += ([DateTimeOffset]::Now - $timeline.LastUpdatedTime).TotalSeconds * $rate
}
$canSeek = $play.Controls.IsPlaybackPositionEnabled -and $end -gt 0
if ($env:PAD_SEEK -and $canSeek) {
    $target = [double]$env:PAD_SEEK
    if ($env:PAD_SEEK -match '^[+-]') { $target += $pos }
    $target = [Math]::Min($end, [Math]::Max(0.0, $target))
    if (Wait-Result ($session.TryChangePlaybackPositionAsync([long]($target * 10000000))) ([bool])) {
        $pos = $target
    } else { $canSeek = $false }
}
$props = Wait-Result ($session.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties,Windows.Media.Control,ContentType=WindowsRuntime])
$cover = ''
if ($props.Thumbnail -and !$env:PAD_SEEK) {
    try {
        $stream = Wait-Result ($props.Thumbnail.OpenReadAsync()) ([Windows.Storage.Streams.IRandomAccessStreamWithContentType,Windows.Storage.Streams,ContentType=WindowsRuntime])
        if ($stream.Size -gt 0 -and $stream.Size -le 524288) {
            $reader = [Windows.Storage.Streams.DataReader,Windows.Storage.Streams,ContentType=WindowsRuntime]::new($stream)
            $size = Wait-Result ($reader.LoadAsync([uint32]$stream.Size)) ([uint32])
            $bytes = New-Object byte[] $size
            $reader.ReadBytes($bytes)
            $cover = [Convert]::ToBase64String($bytes)
        }
    } catch {}
}
@{Title=$props.Title;Artist=$props.Artist;Position=$pos;Duration=$end;Playing=$playing;Seekable=$canSeek;Cover=$cover} | ConvertTo-Json -Compress
