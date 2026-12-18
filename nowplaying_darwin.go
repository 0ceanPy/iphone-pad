package main

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os/exec"
	"strings"
)

// Query running players only. Never open a URL supplied by a track.
const playerScript = `
function run(argv) {
 ObjC.import("AppKit");
 const players = [];
 for (const id of ["com.apple.Music","com.spotify.client"]) {
   try {
     if (!$.NSRunningApplication.runningApplicationsWithBundleIdentifier(id).count) continue;
     const app = Application(id);
     if (app.running() && app.playerState() !== "stopped")
       players.push({app, id, playing:app.playerState()==="playing"});
   } catch (_) {}
 }
 const selected=players.find(p=>p.playing)||players[0];
 if(!selected) return "{}";
 const {app,id,playing}=selected;
 const track=app.currentTrack;
 const duration=Number(track.duration())/(id==="com.spotify.client"?1000:1);
 let pos=Number(app.playerPosition());
 const cmd=argv[0];
 if(cmd && duration>0){
   pos=Math.min(duration, Math.max(0, /^[+-]/.test(cmd)?pos+Number(cmd):Number(cmd)));
   app.playerPosition=pos;
 }
 return JSON.stringify({Title:track.name(), Artist:track.artist(), Position:pos, Duration:duration, Playing:playing, Seekable:duration>0, Music:id==="com.apple.Music"});
}`

func systemMedia(ctx context.Context, cmd string) (mediaInfo, error) {
	var result struct {
		mediaInfo
		Music bool
	}
	data, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", playerScript, "--", cmd).Output()
	if err == nil {
		err = json.Unmarshal(data, &result)
	}
	if err == nil && result.Music && cmd == "" {
		raw, e := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `if application "Music" is running then tell application "Music" to get raw data of artwork 1 of current track`).Output()
		str := strings.TrimSpace(string(raw))
		if e == nil && strings.HasPrefix(str, "«data ") && strings.HasSuffix(str, "»") && len(str) > 13 && len(str) < 1048576 {
			b, e := hex.DecodeString(str[len("«data ")+4 : len(str)-len("»")])
			if e == nil {
				result.Cover = base64.StdEncoding.EncodeToString(b)
			}
		}
	}
	return result.mediaInfo, err
}
