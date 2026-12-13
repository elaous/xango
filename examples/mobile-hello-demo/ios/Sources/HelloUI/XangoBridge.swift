import Foundation

public protocol XangoBridge {
    func tree() -> String
    func dispatch(rev: Int, id: String, event: String, value: String) throws -> String
}
