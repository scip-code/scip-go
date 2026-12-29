  package closurelocals
//        ^^^^^^^^^^^^^ definition 0.1.test `sg/closurelocals`/
  
//⌄ enclosing_range_start 0.1.test `sg/closurelocals`/describe().
  func describe(name string, body func()) bool { body(); return true }
//     ^^^^^^^^ definition 0.1.test `sg/closurelocals`/describe().
//              kind Function
//              display_name describe
//              signature_documentation
//              > func describe(name string, body func()) bool
//              ^^^^ definition local 0
//                   kind Variable
//                   display_name name
//                   signature_documentation
//                   > var name string
//                           ^^^^ definition local 1
//                                kind Variable
//                                display_name body
//                                signature_documentation
//                                > var body func()
//                                               ^^^^ reference local 1
//                                                                   ⌃ enclosing_range_end 0.1.test `sg/closurelocals`/describe().
  
  var _ = describe("list", func() {
//        ^^^^^^^^ reference 0.1.test `sg/closurelocals`/describe().
   var name string
//     ^^^^ definition local 2
//          kind Variable
//          display_name name
//          signature_documentation
//          > var name string
   describe(name, func() { name = "a" })
// ^^^^^^^^ reference 0.1.test `sg/closurelocals`/describe().
//          ^^^^ reference local 2
//                         ^^^^ reference local 2
  })
  
  var _ = describe("show", func() {
//        ^^^^^^^^ reference 0.1.test `sg/closurelocals`/describe().
   var name int
//     ^^^^ definition local 3
//          kind Variable
//          display_name name
//          signature_documentation
//          > var name int
   describe("b", func() { name++ })
// ^^^^^^^^ reference 0.1.test `sg/closurelocals`/describe().
//                        ^^^^ reference local 3
  })
  
