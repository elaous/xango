import Foundation

/// Runs the demo in Swift so the app works without the Go library.
public final class SampleBridge: XangoBridge {
    private var rev = 1
    private var name = "xango"
    private var greetings = 0

    public init() {}

    public func tree() -> String {
        render()
    }

    public func dispatch(rev: Int, id: String, event: String, value: String) throws -> String {
        guard rev == self.rev else {
            throw NSError(domain: "xango", code: 1, userInfo: [NSLocalizedDescriptionKey: "stale tree: event is for revision \(rev), current is \(self.rev)"])
        }
        switch id {
        case "greet": greetings += 1
        case "name": name = value
        default: throw NSError(domain: "xango", code: 2, userInfo: [NSLocalizedDescriptionKey: "no handler for \(id)"])
        }
        self.rev += 1
        return render()
    }

    private func render() -> String {
        let card: [String: Any] = [
            "kind": "column",
            "style": ["padding": 16, "radius": 12, "background": "#F3F4F6"],
            "children": [
                ["kind": "text", "text": "Hello, \(name)!", "level": 1],
                ["kind": "text", "text": "Greeted \(greetings) times.", "style": ["color": "#6B7280", "fontSize": 14]],
                ["kind": "text", "text": "Battery: unavailable", "style": ["color": "#6B7280", "fontSize": 14]],
                ["kind": "textfield", "value": name, "id": "name", "events": ["input"]],
                [
                    "kind": "button", "text": "Greet", "id": "greet", "events": ["click"],
                    "style": ["padding": 8, "radius": 8, "background": "#1A56DB", "color": "#FFFFFF", "bold": true],
                ],
            ],
        ]
        let data = try? JSONSerialization.data(withJSONObject: ["rev": rev, "root": card])
        return String(data: data ?? Data(), encoding: .utf8) ?? "{}"
    }
}
