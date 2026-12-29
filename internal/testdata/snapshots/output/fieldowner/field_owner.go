  package fieldowner
//        ^^^^^^^^^^ definition 0.1.test `sg/fieldowner`/
//                   kind Package
//                   display_name fieldowner
//                   signature_documentation
//                   > package fieldowner
  
  import "github.com/example/deplib"
//        ^^^^^^^^^^^^^^^^^^^^^^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/
  
//⌄ enclosing_range_start 0.1.test `sg/fieldowner`/counter.
  var counter = deplib.CounterOpts{Name: "requests", Help: "Number of requests."}
//    ^^^^^^^ definition 0.1.test `sg/fieldowner`/counter.
//            kind Variable
//            display_name counter
//            signature_documentation
//            > var counter deplib.CounterOpts
//              ^^^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/
//                     ^^^^^^^^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/CounterOpts#
//                                 ^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Name.
//                                                   ^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Help.
//                                                                              ⌃ enclosing_range_end 0.1.test `sg/fieldowner`/counter.
  
//⌄ enclosing_range_start 0.1.test `sg/fieldowner`/opts.
  var opts = deplib.Opts{Name: "requests"}
//    ^^^^ definition 0.1.test `sg/fieldowner`/opts.
//         kind Variable
//         display_name opts
//         signature_documentation
//         > var opts deplib.Opts
//           ^^^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/
//                  ^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#
//                       ^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Name.
//                                       ⌃ enclosing_range_end 0.1.test `sg/fieldowner`/opts.
  
//⌄ enclosing_range_start 0.1.test `sg/fieldowner`/pair.
  var pair = deplib.IntPair{Left: 1, Right: 2}
//    ^^^^ definition 0.1.test `sg/fieldowner`/pair.
//         kind Variable
//         display_name pair
//         signature_documentation
//         > var pair deplib.IntPair
//           ^^^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/
//                  ^^^^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/IntPair#
//                          ^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Left.
//                                   ^^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Right.
//                                           ⌃ enclosing_range_end 0.1.test `sg/fieldowner`/pair.
  
