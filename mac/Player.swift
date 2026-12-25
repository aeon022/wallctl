import AppKit
import AVFoundation

final class Wallpaper: NSObject, NSApplicationDelegate {
    private var windows: [NSWindow] = []
    private var player: AVQueuePlayer?
    private var looper: AVPlayerLooper?
    private var key = ""
    private var asleep = false
    private var syncing: Process?
    private let still = Still()

    func applicationDidFinishLaunching(_ note: Notification) {
        let center = NotificationCenter.default
        center.addObserver(forName: NSApplication.didChangeScreenParametersNotification, object: nil, queue: .main) { _ in
            self.key = ""
            self.reload()
        }
        center.addObserver(forName: NSWindow.didChangeOcclusionStateNotification, object: nil, queue: .main) { _ in
            self.playOrPause()
        }
        let workspace = NSWorkspace.shared.notificationCenter
        workspace.addObserver(forName: NSWorkspace.screensDidSleepNotification, object: nil, queue: .main) { _ in
            self.asleep = true
            self.playOrPause()
        }
        workspace.addObserver(forName: NSWorkspace.screensDidWakeNotification, object: nil, queue: .main) { _ in
            self.asleep = false
            self.playOrPause()
        }
        workspace.addObserver(forName: NSWorkspace.activeSpaceDidChangeNotification, object: nil, queue: .main) { _ in
            self.still.apply()
        }
        Timer.scheduledTimer(withTimeInterval: 2, repeats: true) { _ in self.reload() }
        // new day, or a source that was offline: let wallctl decide again
        Timer.scheduledTimer(withTimeInterval: 60, repeats: true) { _ in self.sync() }
        sync()
        reload()
    }

    private func sync() {
        if syncing?.isRunning == true { return } // a cloud download can take minutes
        let own = URL(fileURLWithPath: CommandLine.arguments[0])
        syncing = try? Process.run(own.deletingLastPathComponent().appendingPathComponent("wallctl"), arguments: ["sync"])
    }

    private func reload() {
        let video = currentVideo("wallpaper")
        if (video?.key ?? "") == key { return }
        key = video?.key ?? ""
        windows.forEach { $0.orderOut(nil) }
        windows = []
        player?.pause()
        player = nil
        looper = nil
        guard let video else {
            still.restore()
            return
        }
        still.show(video.url, key: video.key)
        let (player, looper) = loopingPlayer(video.url)
        self.player = player
        self.looper = looper
        for screen in NSScreen.screens {
            let window = NSWindow(contentRect: screen.frame, styleMask: .borderless, backing: .buffered, defer: false)
            window.isReleasedWhenClosed = false
            window.level = NSWindow.Level(rawValue: Int(CGWindowLevelForKey(.desktopWindow)))
            window.collectionBehavior = [.canJoinAllSpaces, .stationary, .ignoresCycle]
            window.ignoresMouseEvents = true
            window.backgroundColor = .black
            let view = NSView(frame: NSRect(origin: .zero, size: screen.frame.size))
            view.wantsLayer = true
            view.layer?.addSublayer(videoLayer(player, frame: view.bounds))
            window.contentView = view
            window.setFrame(screen.frame, display: true)
            window.orderBack(nil)
            windows.append(window)
        }
        playOrPause()
    }

    private func playOrPause() {
        if !asleep && windows.contains(where: { $0.occlusionState.contains(.visible) }) {
            player?.play()
        } else {
            player?.pause()
        }
    }
}

@main
enum Main {
    static func main() {
        let app = NSApplication.shared
        if CommandLine.arguments.contains("--restore") { // used by `make uninstall`
            Still().restore()
            return
        }
        let delegate = Wallpaper()
        app.delegate = delegate
        app.setActivationPolicy(.accessory)
        app.run()
    }
}
