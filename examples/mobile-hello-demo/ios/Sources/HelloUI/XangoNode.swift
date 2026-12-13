import Foundation

struct XangoStyle: Decodable {
    var padding: Int?
    var radius: Int?
    var fontSize: Int?
    var bold: Bool?
    var background: String?
    var color: String?
}

struct XangoNode: Decodable {
    init(kind: String) {
        self.kind = kind
    }

    let kind: String
    var text: String?
    var value: String?
    var checked: Bool?
    var id: String?
    var events: [String]?
    var level: Int?
    var style: XangoStyle?
    var children: [XangoNode]?

    func textFields() -> [XangoNode] {
        (kind == "textfield" ? [self] : []) + (children ?? []).flatMap { $0.textFields() }
    }
}

struct XangoTree: Decodable {
    let rev: Int
    let root: XangoNode

    static func parse(_ json: String) throws -> XangoTree {
        try JSONDecoder().decode(XangoTree.self, from: Data(json.utf8))
    }
}
