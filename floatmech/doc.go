// Package floatmech provides arbitrary-precision decimal,
// floating point, and numeric string data transfer objects.
//
// # Error Handling Conventions
//
// All public and private methods follow the project error-handling
// conventions defined in skill 'go-coding-style-error-handling'
// using configurations created via
// [errpref.ErrorGenericFactory.NewErrorGenericConfig]:
//
//   - Nil pointer receivers or arguments produce an
//     [errpref.ErrorInputParameterNilPointer] error via
//     [errpref.ErrorGenericFactory.GetErrorInputParameterNilPointer].
//   - Out-of-range input parameters produce an
//     [errpref.ErrorInputParameterOutOfRange] error via
//     [errpref.ErrorGenericFactory.GetErrorInputParameterOutOfRange].
//   - Subordinate function errors are wrapped in an
//     [errpref.ErrorFromFunctionCall] error via
//     [errpref.ErrorGenericFactory.GetErrorFromFunctionCall].
//   - Validation or internal logic failures produce either a wrapped
//     validator error or an [errpref.ErrorNativeToFunction] error via
//     [errpref.ErrorGenericFactory.GetErrorNativeToFunction],
//     depending on the method.
//
// Methods that return (value, error) pairs, where the value is a
// bool or string, return the zero value alongside the non-nil error.
//
// # Source Code Comments
// All public and private methods and functions follow the standard
// source code comment conventions defined in skill
// 'go-coding-style-source-code-comments'.
//
// If Input Parameters, or Return Parameters, have no parameters
// (None), the source code comments will be labeled with 'None.'.
// In these cases, note that 'None' is always followed by a period
// ('.'). Examples:
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// None.
package floatmech

import _ "github.com/MikeAustin71/errpref/v2"
