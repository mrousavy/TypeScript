package checker

import (
	"slices"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
)

// A branded number, such as 'number & { readonly [tag]: T }', declares the results of its arithmetic by including
// references to the global NumberOperator<Op, Left, Right, Result> type. Like ThisType, that type is an empty marker
// that is recognized by its identity. A declaration covers a single ordered pair of operand types and can be provided
// by either operand. An operator that neither operand declares produces an ordinary number, but once an operator is
// declared it can only be applied to operands that match a declaration. The result of a valid operation depends on
// nothing but the operator and the operand types, so it's only determined once for each combination.
type numberOperationKey struct {
	operator ast.Kind
	leftId   TypeId
	rightId  TypeId
}

// Return the type of an operation for which the regular operand checks have succeeded and determined the result to be
// of type number.
func (c *Checker) checkNumberOperator(left *ast.Node, operator ast.Kind, leftType *Type, rightType *Type, errorNode *ast.Node) *Type {
	name := getNumberOperatorName(operator)
	if name == "" || c.globalNumberOperatorType == c.emptyGenericType || isPlainNumberOperand(leftType) && isPlainNumberOperand(rightType) {
		return c.numberType
	}
	// Declared results aren't related to type parameters, so generic operands are represented by their constraints.
	leftOperand := c.getBaseConstraintOrType(leftType)
	rightOperand := c.getBaseConstraintOrType(rightType)
	key := numberOperationKey{operator: operator, leftId: leftOperand.id, rightId: rightOperand.id}
	cachedType := c.numberOperations[key]
	declaresOperator := func(t *Type) bool { return c.declaresNumberOperator(t, name) }
	if (leftOperand.flags|rightOperand.flags)&TypeFlagsAnyOrUnknown != 0 ||
		cachedType == nil && !someType(leftOperand, declaresOperator) && !someType(rightOperand, declaresOperator) ||
		ast.IsAssignmentOperator(operator) && !c.hasSameReadAndWriteType(left) {
		return c.numberType
	}
	if cachedType != nil {
		return cachedType
	}
	leftOperand = c.getReducedType(leftOperand)
	rightOperand = c.getReducedType(rightOperand)
	// Without an error, a declaration file shouldn't expose anything but the type of ordinary arithmetic.
	if !c.checkCrossProductUnion([]*Type{leftOperand, rightOperand}) {
		return core.IfElse(c.isInUncheckedFile(errorNode), c.numberType, c.errorType)
	}
	// While the control flow of a loop is being analyzed, operands can have transient types that are incomplete or that
	// can't occur. An operation without a result then has the silent never type, such that it doesn't affect the types of
	// the variables in the loop. Any error is reported once the operation is checked with the resulting types.
	isTransient := len(c.flowLoopStack) != 0
	rightTypes := rightOperand.Distributed()
	var resultTypes []*Type
	for _, l := range leftOperand.Distributed() {
		for _, r := range rightTypes {
			resultType := c.getNumberOperatorResult(l, r, name)
			switch {
			case resultType != nil:
				if len(resultTypes) == 0 || resultTypes[len(resultTypes)-1] != resultType {
					resultTypes = append(resultTypes, resultType)
				}
			case c.isInUncheckedFile(errorNode):
				return c.numberType
			case !isTransient:
				c.reportOperatorError(leftType, operator, rightType, errorNode, nil /*isRelated*/)
				return c.errorType
			}
		}
	}
	if len(resultTypes) == 0 {
		return core.IfElse(isTransient, c.silentNeverType, c.numberType)
	}
	resultType := c.getUnionType(resultTypes)
	if !isTransient {
		c.numberOperations[key] = resultType
	}
	return resultType
}

func getNumberOperatorName(operator ast.Kind) string {
	switch operator {
	case ast.KindPlusToken, ast.KindPlusEqualsToken:
		return "+"
	case ast.KindMinusToken, ast.KindMinusEqualsToken:
		return "-"
	case ast.KindAsteriskToken, ast.KindAsteriskEqualsToken:
		return "*"
	case ast.KindSlashToken, ast.KindSlashEqualsToken:
		return "/"
	}
	return ""
}

func isPlainNumberOperand(t *Type) bool {
	return t.flags&TypeFlagsPrimitive != 0 || isPrimitiveUnion(t)
}

// Return true if errors are never reported in the file that contains the given node.
func (c *Checker) isInUncheckedFile(node *ast.Node) bool {
	file := ast.GetSourceFileOfNode(node)
	return c.compilerOptions.NoCheck.IsTrue() ||
		(ast.IsSourceFileJS(file) || file.CheckJsDirective != nil) && !ast.IsCheckJSEnabledForFile(file, c.compilerOptions)
}

// Return the type arguments of a reference to the global NumberOperator<Op, Left, Right, Result> type that declares the
// given operator, or nil for any other type.
func (c *Checker) getNumberOperatorArguments(t *Type, name string) []*Type {
	if c.isNumberOperatorMarker(t) {
		typeArguments := c.getTypeArguments(t)
		if someType(typeArguments[0], func(t *Type) bool { return t.flags&TypeFlagsStringLiteral != 0 && getStringLiteralValue(t) == name }) {
			return typeArguments
		}
	}
	return nil
}

func (c *Checker) isNumberOperatorMarker(t *Type) bool {
	return c.isReferenceToType(t, c.globalNumberOperatorType)
}

// Return true if the given type is a branded number that declares the given operator.
func (c *Checker) declaresNumberOperator(t *Type, name string) bool {
	return t.flags&TypeFlagsIntersection != 0 &&
		core.Some(t.Types(), func(t *Type) bool { return c.getNumberOperatorArguments(t, name) != nil }) &&
		c.isBrandedNumber(t)
}

// Return true if the given type is a number with a brand. A type that every number is assignable to, such as number
// intersected with nothing but markers and optional properties, has no brand because its values can come from anywhere.
// Members that augment the marker interface aren't a brand either, because every marker has them.
func (c *Checker) isBrandedNumber(t *Type) bool {
	if t.flags&TypeFlagsIntersection == 0 {
		return false
	}
	brand := t
	if !c.isEmptyObjectType(c.globalNumberOperatorType) {
		brand = c.getIntersectionType(core.Filter(t.Types(), func(t *Type) bool { return !c.isNumberOperatorMarker(t) }))
	}
	return core.Some(t.Types(), func(constituent *Type) bool {
		return constituent.flags&TypeFlagsNumberLike != 0 && !c.isTypeAssignableTo(constituent, brand)
	})
}

// Return the result type of an operation on the given operand types, or nil if the operator is declared but none of the
// declarations match. Neither the order of declarations nor subtyping resolves a disagreement between multiple matching
// declarations.
func (c *Checker) getNumberOperatorResult(left *Type, right *Type, name string) *Type {
	var resultType *Type
	var declaringTypes []*Type
	for _, operand := range [...]*Type{left, right} {
		if !c.declaresNumberOperator(operand, name) {
			continue
		}
		for _, marker := range operand.Types() {
			typeArguments := c.getNumberOperatorArguments(marker, name)
			// Operands with a common brand share its declarations.
			if typeArguments == nil || slices.Contains(declaringTypes, marker) ||
				!c.isNumberOperand(left, typeArguments[1]) || !c.isNumberOperand(right, typeArguments[2]) {
				continue
			}
			t := c.getNormalizedType(typeArguments[3], false /*writing*/)
			if resultType == nil && c.isNumberOperatorResult(t) {
				resultType = t
			} else if resultType == nil || !c.isSameNumberOperatorResult(t, resultType) {
				return nil
			}
		}
		declaringTypes = operand.Types()
	}
	if declaringTypes == nil {
		return c.numberType
	}
	return resultType
}

// Return true if the given result types are identical and declare the same operators. Type identity doesn't cover the
// latter, because it ignores the type arguments of an empty interface.
func (c *Checker) isSameNumberOperatorResult(t1 *Type, t2 *Type) bool {
	return t1 == t2 || c.isTypeIdenticalTo(t1, t2) && slices.Equal(c.getNumberOperatorMarkers(t1), c.getNumberOperatorMarkers(t2))
}

func (c *Checker) getNumberOperatorMarkers(t *Type) []*Type {
	if t.flags&TypeFlagsIntersection == 0 {
		return nil
	}
	return core.Filter(t.Types(), c.isNumberOperatorMarker)
}

// Return true if an operand of the source type matches a declared operand of the target type. Brands and enums are
// subtypes of number, but a declared operand of type number matches only numbers without such an identity.
func (c *Checker) isNumberOperand(source *Type, target *Type) bool {
	return someType(c.getNormalizedType(target, false /*writing*/), func(target *Type) bool {
		if target.flags&TypeFlagsNumberLike != 0 {
			return source.flags&TypeFlagsNumberLike != 0 &&
				(source.flags&TypeFlagsEnumLike != 0) == (target.flags&TypeFlagsEnumLike != 0) &&
				c.isTypeSubtypeOf(source, target)
		}
		return c.isBrandedNumber(target) && c.isTypeSubtypeOf(source, target)
	})
}

// Return true if the given type can be the result of an arithmetic operation, i.e. if it is number or a branded number.
// Like a type assertion, a declaration is trusted to choose the brand, and the types of its tags are opaque. However,
// arithmetic never produces a particular literal or enum member, an instance of a class, nor something that can be
// indexed, called, or constructed. The latter also applies to the members of a brand, because invoking one is certain
// to fail. If the type is generic, this has to be true for all of its instantiations.
func (c *Checker) isNumberOperatorResult(t *Type) bool {
	return t == c.numberType || c.isBrandedNumber(t) && core.Every(t.Types(), func(t *Type) bool {
		return t == c.numberType || t.flags&TypeFlagsObject != 0 &&
			(t.symbol == nil || t.symbol.Flags()&ast.SymbolFlagsClass == 0) &&
			!c.isPossiblyCallable(t) &&
			len(c.getIndexInfosOfType(t)) == 0 &&
			!(c.isGenericMappedType(t) && c.isPossiblyCallable(c.getTemplateTypeFromMappedType(t))) &&
			!core.Some(c.getPropertiesOfType(t), func(prop *ast.Symbol) bool { return c.isPossiblyCallable(c.getTypeOfSymbol(prop)) })
	})
}

// Return true if some value of the given type is known to be a function or constructor. A type parameter can represent
// such a type unless its constraint excludes functions.
func (c *Checker) isPossiblyCallable(t *Type) bool {
	switch {
	case t.flags&TypeFlagsUnionOrIntersection != 0:
		return core.Some(t.Types(), c.isPossiblyCallable)
	case t.flags&TypeFlagsInstantiableNonPrimitive != 0:
		constraint := c.getBaseConstraintOfType(t)
		return constraint == nil || c.isTypeAssignableTo(c.globalFunctionType, constraint) || c.isPossiblyCallable(constraint)
	}
	return t.flags&TypeFlagsObject != 0 && c.isFunctionObjectType(t)
}

// Return true if a compound assignment to the given target reads and writes the same type. The checker only determines
// one of the types in the following cases, so it can't be used for both when an accessor or a union of keys causes them
// to differ: An element access has the type to write, and a property access that is nested in parentheses or an assertion
// has the type that was read. An accessor without a getter has the type of its setter, but reading it isn't meaningful.
func (c *Checker) hasSameReadAndWriteType(target *ast.Node) bool {
	node := ast.SkipOuterExpressions(target, ast.OEKParentheses|ast.OEKNonNullAssertions|ast.OEKSatisfies)
	isSetonlyAccessor := func(prop *ast.Symbol) bool { return prop.Flags()&ast.SymbolFlagsAccessor == ast.SymbolFlagsSetAccessor }
	switch {
	case ast.IsPropertyAccessExpression(node):
		prop := c.getResolvedSymbolOrNil(node)
		return prop == nil || !c.forEachProperty(prop, isSetonlyAccessor) &&
			(node == target || c.isTypeIdenticalTo(c.getTypeOfSymbol(prop), c.getWriteTypeOfSymbol(prop)))
	case ast.IsElementAccessExpression(node):
		objectType := c.getApparentType(c.getTypeOfExpression(node.Expression()))
		indexType := c.getTypeOfExpression(node.AsElementAccessExpression().ArgumentExpression)
		readType := c.getIndexedAccessTypeOrUndefined(objectType, indexType, AccessFlagsNone, nil /*accessNode*/, nil /*alias*/)
		writeType := c.getIndexedAccessTypeOrUndefined(objectType, indexType, AccessFlagsWriting, nil /*accessNode*/, nil /*alias*/)
		return (readType == nil || writeType == nil || c.isTypeIdenticalTo(readType, writeType)) &&
			everyType(c.getBaseConstraintOrType(indexType), func(key *Type) bool {
				if !isTypeUsableAsPropertyName(key) {
					return true
				}
				prop := c.getPropertyOfType(objectType, getPropertyNameFromType(key))
				return prop == nil || !c.forEachProperty(prop, isSetonlyAccessor)
			})
	}
	return true
}
