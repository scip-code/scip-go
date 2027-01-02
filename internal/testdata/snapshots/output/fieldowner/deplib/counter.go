  package deplib
//        ^^^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/
//               kind Package
//               display_name deplib
//               signature_documentation
//               > package deplib
  
//⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/CounterOpts#
  // CounterOpts has the fields of Opts, which Opts declares.
  type CounterOpts Opts
//     ^^^^^^^^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/CounterOpts#
//                 kind Struct
//                 display_name CounterOpts
//                 signature_documentation
//                 > type CounterOpts struct {
//                 >     Name string
//                 >     Help string
//                 > }
//                 documentation
//                 > CounterOpts has the fields of Opts, which Opts declares.
//                 ^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#
//                    ⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/CounterOpts#
  
//⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/IntPair#
  type IntPair Pair[int]
//     ^^^^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/IntPair#
//             kind Struct
//             display_name IntPair
//             signature_documentation
//             > type IntPair struct {
//             >     Left  int
//             >     Right int
//             > }
//             ^^^^ reference github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#
//                     ⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/IntPair#
  
