import AppKit
import AVFoundation

/// Makes a frame of the wallpaper video the macOS wallpaper, so that lock screen, Settings
/// and the moments without the video window match it. "Off" brings back what was there before.
final class Still {
    private let dir = URL(fileURLWithPath: NSHomeDirectory() + "/.config/wallctl")
    private var image: URL?
    private var previousFile: URL { dir.appendingPathComponent("previous-wallpaper") }

    func show(_ video: URL, key: String) {
        // macOS caches wallpapers by path, so every video needs its own file name
        let hash = key.utf8.reduce(UInt64(14695981039346656037)) { ($0 ^ UInt64($1)) &* 1099511628211 }
        let folder = dir.appendingPathComponent("still-\(String(hash, radix: 16))")
        // Settings shows the file name; the key ends in "<source>|<size>|<time>"
        let source = key.dropFirst(video.path.count).prefix { $0 != "|" }
        let name = URL(fileURLWithPath: String(source)).deletingPathExtension().lastPathComponent
            .replacingOccurrences(of: #"\.\d+x\d+$"#, with: "", options: .regularExpression)
            .replacingOccurrences(of: "-", with: " ")
        let target = folder.appendingPathComponent("wallctl – \(name).png")
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        let generator = AVAssetImageGenerator(asset: AVURLAsset(url: video))
        generator.appliesPreferredTrackTransform = true
        generator.generateCGImageAsynchronously(for: CMTime(seconds: 1, preferredTimescale: 600)) { frame, _, error in
            guard let frame,
                  let png = NSBitmapImageRep(cgImage: frame).representation(using: .png, properties: [:]),
                  (try? png.write(to: target, options: .atomic)) != nil
            else {
                NSLog("wallctl: no still from %@: %@", video.path, String(describing: error))
                return
            }
            DispatchQueue.main.async {
                self.rememberPrevious()
                self.image = target
                self.apply()
                self.removeStills(except: folder)
            }
        }
    }

    /// macOS sets the wallpaper for the visible Space only; call again after a Space change.
    func apply() {
        guard let image else { return }
        set(image)
    }

    func restore() {
        image = nil
        guard let path = try? String(contentsOf: previousFile, encoding: .utf8),
              FileManager.default.fileExists(atPath: path)
        else { return }
        set(URL(fileURLWithPath: path))
    }

    private func set(_ url: URL) {
        let options: [NSWorkspace.DesktopImageOptionKey: Any] = [
            .imageScaling: NSImageScaling.scaleProportionallyUpOrDown.rawValue,
            .allowClipping: true,
        ]
        for screen in NSScreen.screens where NSWorkspace.shared.desktopImageURL(for: screen) != url {
            do {
                try NSWorkspace.shared.setDesktopImageURL(url, for: screen, options: options)
            } catch {
                NSLog("wallctl: cannot set the wallpaper: %@", error.localizedDescription)
            }
        }
    }

    private func rememberPrevious() {
        guard let screen = NSScreen.main, let url = NSWorkspace.shared.desktopImageURL(for: screen),
              !url.path.hasPrefix(dir.path + "/")
        else { return }
        try? url.path.write(to: previousFile, atomically: true, encoding: .utf8)
    }

    private func removeStills(except keep: URL) {
        let files = (try? FileManager.default.contentsOfDirectory(atPath: dir.path)) ?? []
        for name in files where name.hasPrefix("still-") && name != keep.lastPathComponent {
            try? FileManager.default.removeItem(at: dir.appendingPathComponent(name))
        }
    }
}
