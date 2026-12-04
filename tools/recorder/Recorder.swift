import AppKit
import CoreGraphics
import CryptoKit
import Foundation

struct Configuration: Decodable {
    let owner_pid: Int32
    let answer_path: String
    let goal_sha256: String
    let output_path: String
    let stop_path: String
}

struct StopRequest: Decodable {
    let reason: String
    let cutoff_ms: Int64
}

private func nowMS() -> Int64 { Int64(Date().timeIntervalSince1970 * 1000) }

private func sha256(_ data: Data) -> String {
    SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
}

private func normalizedHash(_ data: Data) -> String? {
    guard var text = String(data: data, encoding: .utf8) else { return nil }
    text = text.replacingOccurrences(of: "\r\n", with: "\n")
    if text.hasSuffix("\n") { text.removeLast() }
    return sha256(Data(text.utf8))
}

private let keyNames: [Int64: String] = [
    0: "a", 1: "s", 2: "d", 3: "f", 4: "h", 5: "g", 6: "z", 7: "x", 8: "c", 9: "v",
    11: "b", 12: "q", 13: "w", 14: "e", 15: "r", 16: "y", 17: "t", 18: "1", 19: "2",
    20: "3", 21: "4", 22: "6", 23: "5", 24: "=", 25: "9", 26: "7", 27: "-", 28: "8",
    29: "0", 30: "]", 31: "o", 32: "u", 33: "[", 34: "i", 35: "p", 36: "enter",
    37: "l", 38: "j", 39: "'", 40: "k", 41: ";", 42: "\\", 43: ",", 44: "/", 45: "n",
    46: "m", 47: ".", 48: "tab", 49: "space", 50: "`", 51: "backspace", 53: "escape",
    76: "keypad-enter", 96: "f5", 97: "f6", 98: "f7", 99: "f3", 100: "f8", 101: "f9",
    103: "f11", 109: "f10", 111: "f12", 115: "home", 116: "pageup", 117: "delete",
    118: "f4", 119: "end", 120: "f2", 121: "pagedown", 122: "f1", 123: "left",
    124: "right", 125: "down", 126: "up",
]

final class Recorder: NSObject {
    private let config: Configuration
    private let output: FileHandle
    private let writer = DispatchQueue(label: "dev.daily-vim.recorder.writer")
    private var writeFailed = false
    private var tap: CFMachPort?
    private var timer: Timer?
    private var statusItem: NSStatusItem?
    private var target: NSRunningApplication?
    private var sequence = 0
    private var ended = false
    private var paused = false

    init(config: Configuration) throws {
        self.config = config
        self.output = try FileHandle(forWritingTo: URL(fileURLWithPath: config.output_path))
        super.init()
        try output.seekToEnd()
    }

    private func emit(_ kind: String, _ fields: [String: Any] = [:]) {
        sequence += 1
        var event = fields
        event["kind"] = kind
        event["seq"] = sequence
        event["time_ms"] = nowMS()
        event["helper_pid"] = ProcessInfo.processInfo.processIdentifier
        do {
            var data = try JSONSerialization.data(withJSONObject: event, options: [.sortedKeys])
            data.append(10)
            writer.async { [self] in
                guard !writeFailed else { return }
                do {
                    try output.write(contentsOf: data)
                } catch {
                    writeFailed = true
                    DispatchQueue.main.async { [self] in finish("capture_write_failed") }
                }
            }
        } catch {
            fputs("Cannot encode recorder event: \(error)\n", stderr)
            finish("event_encoding_failed")
        }
    }

    func start() {
        guard CGPreflightListenEventAccess() else {
            _ = CGRequestListenEventAccess()
            fail("input_monitoring_required", "Allow Daily Vim Recorder in System Settings > Privacy & Security > Input Monitoring, then start a new recording.")
            return
        }
        let applications = NSRunningApplication.runningApplications(withBundleIdentifier: "dev.zed.Zed")
        let front = NSWorkspace.shared.frontmostApplication
        target = applications.first { $0.processIdentifier == front?.processIdentifier }
        if target == nil && applications.count == 1 { target = applications[0] }
        guard let target else {
            fail("zed_not_running", "Open the official Zed app and focus the practice window.")
            return
        }
        let mask = (UInt64(1) << CGEventType.keyDown.rawValue)
            | (UInt64(1) << CGEventType.leftMouseDown.rawValue)
            | (UInt64(1) << CGEventType.rightMouseDown.rawValue)
        tap = CGEvent.tapCreateForPid(
            pid: target.processIdentifier,
            place: .headInsertEventTap,
            options: .listenOnly,
            eventsOfInterest: mask,
            callback: { _, type, event, info in
                guard let info else { return Unmanaged.passUnretained(event) }
                let recorder = Unmanaged<Recorder>.fromOpaque(info).takeUnretainedValue()
                recorder.handle(type, event)
                return Unmanaged.passUnretained(event)
            },
            userInfo: Unmanaged.passUnretained(self).toOpaque()
        )
        guard let tap else {
            fail("event_tap_denied", "macOS could not create a passive event tap for Zed. Check Input Monitoring permission and restart the recorder.")
            return
        }
        guard let source = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, tap, 0) else {
            fail("event_tap_failed", "Could not attach the event tap to the run loop.")
            return
        }
        CFRunLoopAddSource(CFRunLoopGetMain(), source, .commonModes)
        CGEvent.tapEnable(tap: tap, enable: true)
        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        statusItem?.button?.title = "● Vim"
        statusItem?.button?.contentTintColor = .systemRed
        let menu = NSMenu()
        menu.addItem(withTitle: "Recording Zed keys for Daily Vim", action: nil, keyEquivalent: "")
        let stop = NSMenuItem(title: "Stop Recording", action: #selector(stopFromMenu), keyEquivalent: "")
        stop.target = self
        menu.addItem(stop)
        statusItem?.menu = menu
        let data = try? Data(contentsOf: URL(fileURLWithPath: config.answer_path))
        let version = target.bundleURL.flatMap(Bundle.init(url:))?.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "unknown"
        emit("ready", ["answer_sha256": data.map(sha256) ?? "", "zed_version": version])
        let monitor = Timer(timeInterval: 0.1, repeats: true) { [self] _ in poll() }
        timer = monitor
        RunLoop.main.add(monitor, forMode: .common)
        poll()
    }

    private func fail(_ reason: String, _ message: String) {
        emit("error", ["reason": reason, "message": message])
        finish(reason)
    }

    private func updateFocus() -> Bool {
        let active = NSWorkspace.shared.frontmostApplication?.processIdentifier == target?.processIdentifier
        if active == paused {
            paused = !active
            emit(paused ? "paused" : "resumed")
            statusItem?.button?.title = paused ? "Ⅱ Vim" : "● Vim"
            statusItem?.button?.contentTintColor = paused ? .secondaryLabelColor : .systemRed
        }
        return active
    }

    private func handle(_ type: CGEventType, _ event: CGEvent) {
        guard !ended else { return }
        if type == .tapDisabledByTimeout {
            emit("gap", ["reason": "event_tap_timeout"])
            if let tap { CGEvent.tapEnable(tap: tap, enable: true) }
            return
        }
        if type == .tapDisabledByUserInput {
            fail("event_tap_disabled", "The event tap was disabled by macOS.")
            return
        }
        guard updateFocus() else { return }
        if type == .leftMouseDown || type == .rightMouseDown {
            emit("mouse_down", ["key": type == .leftMouseDown ? "left" : "right"])
            return
        }
        guard type == .keyDown else { return }
        let code = event.getIntegerValueField(.keyboardEventKeycode)
        var modifiers: [String] = []
        for (flag, name) in [(CGEventFlags.maskControl, "ctrl"), (.maskAlternate, "alt"), (.maskShift, "shift"), (.maskCommand, "cmd"), (.maskSecondaryFn, "fn"), (.maskAlphaShift, "caps_lock")] {
            if event.flags.contains(flag) { modifiers.append(name) }
        }
        var characters = [UniChar](repeating: 0, count: 64)
        var count = 0
        event.keyboardGetUnicodeString(maxStringLength: characters.count, actualStringLength: &count, unicodeString: &characters)
        let text = String(utf16CodeUnits: characters, count: min(count, characters.count))
        emit("key_down", [
            "key": keyNames[code] ?? "keycode-\(code)",
            "key_code": code,
            "text": text,
            "modifiers": modifiers,
            "repeat": event.getIntegerValueField(.keyboardEventAutorepeat) != 0,
        ])
    }

    private func poll() {
        guard !ended else { return }
        if kill(config.owner_pid, 0) != 0 && errno == ESRCH {
            finish("trainer_closed")
            return
        }
        if let data = try? Data(contentsOf: URL(fileURLWithPath: config.stop_path)) {
            do {
                let request = try JSONDecoder().decode(StopRequest.self, from: data)
                finish(request.reason, cutoff: request.cutoff_ms)
            } catch {
                fail("invalid_stop_request", "The recording stop request is invalid.")
            }
            return
        }
        if target?.isTerminated == true {
            finish("zed_closed")
            return
        }
        _ = updateFocus()
        do {
            let url = URL(fileURLWithPath: config.answer_path)
            let data = try Data(contentsOf: url)
            if normalizedHash(data) == config.goal_sha256 {
                let attributes = try FileManager.default.attributesOfItem(atPath: config.answer_path)
                let modified = attributes[.modificationDate] as? Date
                finish("passed", cutoff: modified.map { Int64($0.timeIntervalSince1970 * 1000) }, answer: data)
            }
        } catch {
            fail("answer_read_failed", "The practice file could not be read.")
        }
    }

    @objc private func stopFromMenu() { finish("manual") }

    private func finish(_ reason: String, cutoff: Int64? = nil, answer: Data? = nil) {
        guard !ended else { return }
        ended = true
        timer?.invalidate()
        if let tap { CGEvent.tapEnable(tap: tap, enable: false) }
        var fields: [String: Any] = ["reason": reason, "cutoff_ms": cutoff ?? nowMS()]
        let saved = answer ?? (try? Data(contentsOf: URL(fileURLWithPath: config.answer_path)))
        if let saved, let text = String(data: saved, encoding: .utf8) {
            fields["answer_text"] = text
            fields["answer_sha256"] = sha256(saved)
        }
        emit("stopped", fields)
        writer.sync {}
        try? output.close()
        if let statusItem { NSStatusBar.system.removeStatusItem(statusItem) }
        NSApplication.shared.terminate(nil)
    }
}

@main enum Main {
    static func main() {
        if CommandLine.arguments.contains("--check") {
            print("{\"platform\":\"macos\",\"input_monitoring_granted\":\(CGPreflightListenEventAccess())}")
            return
        }
        guard let index = CommandLine.arguments.firstIndex(of: "--session"), index + 1 < CommandLine.arguments.count else {
            fputs("Launch Daily Vim Recorder from the trainer's R shortcut.\n", stderr)
            exit(1)
        }
        do {
            let path = CommandLine.arguments[index + 1]
            let configuration = try JSONDecoder().decode(Configuration.self, from: Data(contentsOf: URL(fileURLWithPath: path)))
            let app = NSApplication.shared
            app.setActivationPolicy(.accessory)
            let recorder = try Recorder(config: configuration)
            DispatchQueue.main.async { recorder.start() }
            withExtendedLifetime(recorder) { app.run() }
        } catch {
            fputs("Cannot start Daily Vim Recorder: \(error)\n", stderr)
            exit(1)
        }
    }
}
