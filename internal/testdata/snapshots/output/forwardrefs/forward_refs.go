  package forwardrefs
//        ^^^^^^^^^^^ definition 0.1.test `sg/forwardrefs`/
//                    kind Package
//                    display_name forwardrefs
//                    signature_documentation
//                    > package forwardrefs
  
//⌄ enclosing_range_start 0.1.test `sg/forwardrefs`/E#
  // E is unrelated to the type parameters called E below.
  type E struct{}
//     ^ definition 0.1.test `sg/forwardrefs`/E#
//       kind Struct
//       display_name E
//       signature_documentation
//       > type E struct{}
//       documentation
//       > E is unrelated to the type parameters called E below.
//              ⌃ enclosing_range_end 0.1.test `sg/forwardrefs`/E#
  
//⌄ enclosing_range_start 0.1.test `sg/forwardrefs`/Last().
  func Last[S ~[]E, E any](s S) E { return s[len(s)-1] }
//     ^^^^ definition 0.1.test `sg/forwardrefs`/Last().
//          kind Function
//          display_name Last
//          signature_documentation
//          > func Last[S ~[]E, E any](s S) E
//          ^ definition local 0
//            kind Interface
//            display_name S
//            signature_documentation
//            > type parameter S ~[]E
//               ^ reference local 1
//                  ^ definition local 1
//                    kind Interface
//                    display_name E
//                    signature_documentation
//                    > type parameter E any
//                         ^ definition local 2
//                           kind Variable
//                           display_name s
//                           signature_documentation
//                           > var s S
//                           ^ reference local 0
//                              ^ reference local 1
//                                         ^ reference local 2
//                                               ^ reference local 2
//                                                     ⌃ enclosing_range_end 0.1.test `sg/forwardrefs`/Last().
  
//⌄ enclosing_range_start 0.1.test `sg/forwardrefs`/Keys().
  func Keys[M ~map[K]V, K comparable, V any](m M) []K { return nil }
//     ^^^^ definition 0.1.test `sg/forwardrefs`/Keys().
//          kind Function
//          display_name Keys
//          signature_documentation
//          > func Keys[M ~map[K]V, K comparable, V any](m M) []K
//          ^ definition local 3
//            kind Interface
//            display_name M
//            signature_documentation
//            > type parameter M ~map[K]V
//                 ^ reference local 4
//                   ^ reference local 5
//                      ^ definition local 4
//                        kind Interface
//                        display_name K
//                        signature_documentation
//                        > type parameter K comparable
//                                    ^ definition local 5
//                                      kind Interface
//                                      display_name V
//                                      signature_documentation
//                                      > type parameter V any
//                                           ^ definition local 6
//                                             kind Variable
//                                             display_name m
//                                             signature_documentation
//                                             > var m M
//                                             ^ reference local 3
//                                                  ^ reference local 4
//                                                                 ⌃ enclosing_range_end 0.1.test `sg/forwardrefs`/Keys().
  
//⌄ enclosing_range_start 0.1.test `sg/forwardrefs`/Stack#
//                                  ⌄ enclosing_range_start 0.1.test `sg/forwardrefs`/Stack#items.
  type Stack[S ~[]T, T any] struct{ items S }
//     ^^^^^ definition 0.1.test `sg/forwardrefs`/Stack#
//           kind Struct
//           display_name Stack
//           signature_documentation
//           > type Stack struct{ items S }
//           ^ definition local 7
//             kind Interface
//             display_name S
//             signature_documentation
//             > type parameter S ~[]T
//                ^ reference local 8
//                   ^ definition local 8
//                     kind Interface
//                     display_name T
//                     signature_documentation
//                     > type parameter T any
//                                  ^^^^^ definition 0.1.test `sg/forwardrefs`/Stack#items.
//                                        kind Field
//                                        display_name items
//                                        signature_documentation
//                                        > struct field items S
//                                        ^ reference local 7
//                                        ⌃ enclosing_range_end 0.1.test `sg/forwardrefs`/Stack#items.
//                                          ⌃ enclosing_range_end 0.1.test `sg/forwardrefs`/Stack#
  
//⌄ enclosing_range_start 0.1.test `sg/forwardrefs`/retry().
  func retry(attempts int) {
//     ^^^^^ definition 0.1.test `sg/forwardrefs`/retry().
//           kind Function
//           display_name retry
//           signature_documentation
//           > func retry(attempts int)
//           ^^^^^^^^ definition local 9
//                    kind Variable
//                    display_name attempts
//                    signature_documentation
//                    > var attempts int
   for range attempts {
//           ^^^^^^^^ reference local 9
    if attempts > 3 {
//     ^^^^^^^^ reference local 9
     goto done
//        ^^^^ reference local 10
    }
   }
  done:
//^^^^ definition local 10
//     display_name done
//     signature_documentation
//     > label done
  }
//⌃ enclosing_range_end 0.1.test `sg/forwardrefs`/retry().
  
