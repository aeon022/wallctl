import AVFoundation

/// The local copy `wallctl sync` keeps for a slot, plus a key that changes with its content.
func currentVideo(_ slot: String) -> (url: URL, key: String)? {
    // getpwuid: inside the screen saver sandbox NSHomeDirectory() is the container
    let home = String(cString: getpwuid(getuid())!.pointee.pw_dir)
    let dir = URL(fileURLWithPath: home + "/.config/wallctl/current")
    for ext in ["mp4", "mov", "m4v"] {
        let url = dir.appendingPathComponent("\(slot).\(ext)")
        if FileManager.default.fileExists(atPath: url.path) {
            let mark = try? String(contentsOf: dir.appendingPathComponent("\(slot).src"), encoding: .utf8)
            return (url, url.path + (mark ?? ""))
        }
    }
    return nil
}

/// A muted player that repeats the file forever.
func loopingPlayer(_ url: URL) -> (AVQueuePlayer, AVPlayerLooper) {
    let player = AVQueuePlayer()
    player.isMuted = true
    player.preventsDisplaySleepDuringVideoPlayback = false
    return (player, AVPlayerLooper(player: player, templateItem: AVPlayerItem(url: url)))
}

func videoLayer(_ player: AVPlayer, frame: CGRect) -> AVPlayerLayer {
    let layer = AVPlayerLayer(player: player)
    layer.frame = frame
    layer.videoGravity = .resizeAspectFill
    return layer
}
