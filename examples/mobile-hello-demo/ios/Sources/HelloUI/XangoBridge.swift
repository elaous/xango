import Foundation

public protocol XangoBridge {
    func tree() -> String
    func dispatch(rev: Int, id: String, event: String, value: String) throws -> String
    func refresh() throws -> String
}

public extension XangoBridge {
    func refresh() throws -> String { tree() }
}
