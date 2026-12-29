  package closurelocals
//        ^^^^^^^^^^^^^ definition 0.1.test `sg/closurelocals`/
  
  import "fmt"
//        ^^^ reference github.com/golang/go/src go1.22 fmt/
  
//⌄ enclosing_range_start 0.1.test `sg/closurelocals`/routes.
  // Each closure has its own w, args and count. None of them is visible outside
  // of its closure, so they must not share a symbol.
  var routes = map[string]func(w fmt.Stringer, args ...string) error{
//    ^^^^^^ definition 0.1.test `sg/closurelocals`/routes.
//           kind Variable
//           display_name routes
//           signature_documentation
//           > var routes map[string]func(w fmt.Stringer, args ...string) error
//           documentation
//           > Each closure has its own w, args and count. None of them is visible outside
//           > of its closure, so they must not share a symbol.
//                             ^ definition local 0
//                               kind Variable
//                               display_name w
//                               signature_documentation
//                               > var w Stringer
//                               ^^^ reference github.com/golang/go/src go1.22 fmt/
//                                   ^^^^^^^^ reference github.com/golang/go/src go1.22 fmt/Stringer#
//                                             ^^^^ definition local 1
//                                                  kind Variable
//                                                  display_name args
//                                                  signature_documentation
//                                                  > var args []string
   "/list": func(w fmt.Stringer, args ...string) error {
//               ^ definition local 2
//                 kind Variable
//                 display_name w
//                 signature_documentation
//                 > var w Stringer
//                 ^^^ reference github.com/golang/go/src go1.22 fmt/
//                     ^^^^^^^^ reference github.com/golang/go/src go1.22 fmt/Stringer#
//                               ^^^^ definition local 3
//                                    kind Variable
//                                    display_name args
//                                    signature_documentation
//                                    > var args []string
    var count = len(args)
//      ^^^^^ definition local 4
//            kind Variable
//            display_name count
//            signature_documentation
//            > var count int
//                  ^^^^ reference local 3
    fmt.Println(w, count)
//  ^^^ reference github.com/golang/go/src go1.22 fmt/
//      ^^^^^^^ reference github.com/golang/go/src go1.22 fmt/Println().
//              ^ reference local 2
//                 ^^^^^ reference local 4
    return nil
   },
   "/show": func(w fmt.Stringer, args ...string) error {
//               ^ definition local 5
//                 kind Variable
//                 display_name w
//                 signature_documentation
//                 > var w Stringer
//                 ^^^ reference github.com/golang/go/src go1.22 fmt/
//                     ^^^^^^^^ reference github.com/golang/go/src go1.22 fmt/Stringer#
//                               ^^^^ definition local 6
//                                    kind Variable
//                                    display_name args
//                                    signature_documentation
//                                    > var args []string
    var count = w.String()
//      ^^^^^ definition local 7
//            kind Variable
//            display_name count
//            signature_documentation
//            > var count string
//              ^ reference local 5
//                ^^^^^^ reference github.com/golang/go/src go1.22 fmt/Stringer#String.
    fmt.Println(args, count)
//  ^^^ reference github.com/golang/go/src go1.22 fmt/
//      ^^^^^^^ reference github.com/golang/go/src go1.22 fmt/Println().
//              ^^^^ reference local 6
//                    ^^^^^ reference local 7
    return nil
   },
  }
//⌃ enclosing_range_end 0.1.test `sg/closurelocals`/routes.
  
//⌄ enclosing_range_start 0.1.test `sg/closurelocals`/result.
  // The field of the returned struct is used in result.go.
//                                 ⌄ enclosing_range_start 0.1.test `sg/closurelocals`/result:$anon_acedb92c774d8f93#Total.
  var result = func(n int) struct{ Total int } {
//    ^^^^^^ definition 0.1.test `sg/closurelocals`/result.
//           kind Variable
//           display_name result
//           signature_documentation
//           > var result func(n int) struct{Total int}
//           documentation
//           > The field of the returned struct is used in result.go.
//                  ^ definition local 8
//                    kind Variable
//                    display_name n
//                    signature_documentation
//                    > var n int
//                                 ^^^^^ definition 0.1.test `sg/closurelocals`/result:$anon_acedb92c774d8f93#Total.
//                                       kind Field
//                                       display_name Total
//                                       signature_documentation
//                                       > struct field Total int
//                                         ⌃ enclosing_range_end 0.1.test `sg/closurelocals`/result:$anon_acedb92c774d8f93#Total.
//                ⌄ enclosing_range_start local 9
   return struct{ Total int }{Total: n}
//                ^^^^^ definition local 9
//                      kind Field
//                      display_name Total
//                      signature_documentation
//                      > field Total int
//                            ^^^^^ reference local 9
//                                   ^ reference local 8
//                        ⌃ enclosing_range_end local 9
  }
//⌃ enclosing_range_end 0.1.test `sg/closurelocals`/result.
  
