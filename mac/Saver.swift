import ScreenSaver
import AVFoundation

@objc(WallctlSaverView)
final class WallctlSaverView: ScreenSaverView {
    private var player: AVQueuePlayer?
    private var looper: AVPlayerLooper?

    override init?(frame: NSRect, isPreview: Bool) {
        super.init(frame: frame, isPreview: isPreview)
        setup()
    }
    required init?(coder: NSCoder) {
        super.init(coder: coder)
        setup()
    }

    private func setup() {
        wantsLayer = true
        // legacyScreenSaver often never calls stopAnimation and keeps playing in the background
        if !isPreview {
            DistributedNotificationCenter.default().addObserver(
                forName: Notification.Name("com.apple.screensaver.willstop"), object: nil, queue: .main
            ) { _ in exit(0) }
        }
    }

    override func startAnimation() {
        super.startAnimation()
        layer?.backgroundColor = NSColor.black.cgColor
        layer?.sublayers?.forEach { $0.removeFromSuperlayer() }
        guard let video = currentVideo("saver") else { return }
        let (player, looper) = loopingPlayer(video.url)
        self.player = player
        self.looper = looper
        let picture = videoLayer(player, frame: bounds)
        picture.autoresizingMask = [.layerWidthSizable, .layerHeightSizable]
        layer?.addSublayer(picture)
        player.play()
    }

    override func stopAnimation() {
        super.stopAnimation()
        player?.pause()
        player = nil
        looper = nil
    }
}
