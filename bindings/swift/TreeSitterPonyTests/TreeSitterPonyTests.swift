import XCTest
import SwiftTreeSitter
import TreeSitterPony

final class TreeSitterPonyTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_pony())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Pony grammar")
    }
}
