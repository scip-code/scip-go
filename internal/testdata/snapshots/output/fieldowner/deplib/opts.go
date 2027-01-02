  package deplib
//        ^^^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/
  
//⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#
  type Opts struct {
//     ^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#
//          kind Struct
//          display_name Opts
//          signature_documentation
//          > type Opts struct {
//          >     Name string
//          >     Help string
//          > }
// ⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Name.
   Name string
// ^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Name.
//      kind Field
//      display_name Name
//      signature_documentation
//      > struct field Name string
//           ⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Name.
// ⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Help.
   Help string
// ^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Help.
//      kind Field
//      display_name Help
//      signature_documentation
//      > struct field Help string
//           ⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#Help.
  }
//⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/Opts#
  
//⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#
  type Pair[T any] struct {
//     ^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#
//          kind Struct
//          display_name Pair
//          signature_documentation
//          > type Pair struct {
//          >     Left  T
//          >     Right T
//          > }
//          ^ definition local 0
//            kind Interface
//            display_name T
//            signature_documentation
//            > type parameter T any
// ⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Left.
// ⌄ enclosing_range_start github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Right.
   Left, Right T
// ^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Left.
//      kind Field
//      display_name Left
//      signature_documentation
//      > struct field Left T
//       ^^^^^ definition github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Right.
//             kind Field
//             display_name Right
//             signature_documentation
//             > struct field Right T
//             ^ reference local 0
//             ⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Left.
//             ⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#Right.
  }
//⌃ enclosing_range_end github.com/example/deplib 0.1.test `github.com/example/deplib`/Pair#
  
