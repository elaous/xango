import Foundation
import SwiftUI

/// Holds the tree Go last sent. Events go to Go one at a time, in order, off the main thread.
/// A text field shows what the user typed; Go's value replaces it only when every edit the user
/// made to that field has been answered, so fast typing is never overwritten.
public final class XangoModel: ObservableObject {
    @Published private(set) var tree: XangoTree
    @Published private(set) var error: String?
    @Published private var fields: [String: String] = [:]

    private let bridge: XangoBridge
    private let queue = DispatchQueue(label: "xango.bridge")
    private var pending: [String: Int] = [:]
    private var queueRev: Int

    public init(bridge: XangoBridge) {
        self.bridge = bridge
        let first = (try? XangoTree.parse(bridge.tree())) ?? XangoTree(rev: 0, root: XangoNode(kind: "column"))
        self.tree = first
        self.queueRev = first.rev
        syncFields(first)
    }

    func fieldValue(_ node: XangoNode) -> String {
        guard let id = node.id else { return node.value ?? "" }
        return fields[id] ?? node.value ?? ""
    }

    func click(_ node: XangoNode) {
        guard let id = node.id, node.events?.contains("click") == true else { return }
        send(id: id, event: "click", value: "", edit: false)
    }

    func edit(_ node: XangoNode, _ value: String) {
        guard let id = node.id else { return }
        fields[id] = value
        guard let event = node.events?.first(where: { $0 == "input" || $0 == "change" }) else { return }
        pending[id, default: 0] += 1
        send(id: id, event: event, value: value, edit: true)
    }

    func toggle(_ node: XangoNode, _ checked: Bool) {
        guard let id = node.id, node.events?.contains("change") == true else { return }
        send(id: id, event: "change", value: checked ? "true" : "false", edit: false)
    }

    /// Asks Go to render again, for example after the battery changed. Safe to call from any thread.
    public func refresh() {
        queue.async { [bridge] in
            let next = (try? bridge.refresh()).flatMap { try? XangoTree.parse($0) }
            guard let next = next else { return }
            self.queueRev = next.rev
            DispatchQueue.main.async { self.apply(next) }
        }
    }

    private func send(id: String, event: String, value: String, edit: Bool) {
        queue.async { [bridge] in
            var next: XangoTree?
            var failure: Error?
            do {
                next = try XangoTree.parse(try bridge.dispatch(rev: self.queueRev, id: id, event: event, value: value))
            } catch {
                failure = error
                next = try? XangoTree.parse(bridge.tree())
            }
            if let next = next { self.queueRev = next.rev }
            DispatchQueue.main.async {
                if edit { self.pending[id, default: 1] -= 1 }
                self.error = failure?.localizedDescription
                if let next = next { self.apply(next) }
            }
        }
    }

    private func apply(_ next: XangoTree) {
        tree = next
        syncFields(next)
    }

    private func syncFields(_ next: XangoTree) {
        for field in next.root.textFields() {
            guard let id = field.id, (pending[id] ?? 0) == 0 else { continue }
            fields[id] = field.value ?? ""
        }
    }
}
