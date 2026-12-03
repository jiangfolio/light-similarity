// Code generated from CParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // CParser
import "github.com/antlr4-go/antlr/v4"

// BaseCParserListener is a complete listener for a parse tree produced by CParser.
type BaseCParserListener struct{}

var _ CParserListener = &BaseCParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseCParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseCParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseCParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseCParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterCompilationUnit is called when production compilationUnit is entered.
func (s *BaseCParserListener) EnterCompilationUnit(ctx *CompilationUnitContext) {}

// ExitCompilationUnit is called when production compilationUnit is exited.
func (s *BaseCParserListener) ExitCompilationUnit(ctx *CompilationUnitContext) {}

// EnterConstant is called when production constant is entered.
func (s *BaseCParserListener) EnterConstant(ctx *ConstantContext) {}

// ExitConstant is called when production constant is exited.
func (s *BaseCParserListener) ExitConstant(ctx *ConstantContext) {}

// EnterEnumerationConstant is called when production enumerationConstant is entered.
func (s *BaseCParserListener) EnterEnumerationConstant(ctx *EnumerationConstantContext) {}

// ExitEnumerationConstant is called when production enumerationConstant is exited.
func (s *BaseCParserListener) ExitEnumerationConstant(ctx *EnumerationConstantContext) {}

// EnterPredefinedConstant is called when production predefinedConstant is entered.
func (s *BaseCParserListener) EnterPredefinedConstant(ctx *PredefinedConstantContext) {}

// ExitPredefinedConstant is called when production predefinedConstant is exited.
func (s *BaseCParserListener) ExitPredefinedConstant(ctx *PredefinedConstantContext) {}

// EnterPrimaryExpression is called when production primaryExpression is entered.
func (s *BaseCParserListener) EnterPrimaryExpression(ctx *PrimaryExpressionContext) {}

// ExitPrimaryExpression is called when production primaryExpression is exited.
func (s *BaseCParserListener) ExitPrimaryExpression(ctx *PrimaryExpressionContext) {}

// EnterExprList is called when production exprList is entered.
func (s *BaseCParserListener) EnterExprList(ctx *ExprListContext) {}

// ExitExprList is called when production exprList is exited.
func (s *BaseCParserListener) ExitExprList(ctx *ExprListContext) {}

// EnterGenericSelection is called when production genericSelection is entered.
func (s *BaseCParserListener) EnterGenericSelection(ctx *GenericSelectionContext) {}

// ExitGenericSelection is called when production genericSelection is exited.
func (s *BaseCParserListener) ExitGenericSelection(ctx *GenericSelectionContext) {}

// EnterGenericAssocList is called when production genericAssocList is entered.
func (s *BaseCParserListener) EnterGenericAssocList(ctx *GenericAssocListContext) {}

// ExitGenericAssocList is called when production genericAssocList is exited.
func (s *BaseCParserListener) ExitGenericAssocList(ctx *GenericAssocListContext) {}

// EnterGenericAssociation is called when production genericAssociation is entered.
func (s *BaseCParserListener) EnterGenericAssociation(ctx *GenericAssociationContext) {}

// ExitGenericAssociation is called when production genericAssociation is exited.
func (s *BaseCParserListener) ExitGenericAssociation(ctx *GenericAssociationContext) {}

// EnterPostfixExpression is called when production postfixExpression is entered.
func (s *BaseCParserListener) EnterPostfixExpression(ctx *PostfixExpressionContext) {}

// ExitPostfixExpression is called when production postfixExpression is exited.
func (s *BaseCParserListener) ExitPostfixExpression(ctx *PostfixExpressionContext) {}

// EnterArgumentExpressionList is called when production argumentExpressionList is entered.
func (s *BaseCParserListener) EnterArgumentExpressionList(ctx *ArgumentExpressionListContext) {}

// ExitArgumentExpressionList is called when production argumentExpressionList is exited.
func (s *BaseCParserListener) ExitArgumentExpressionList(ctx *ArgumentExpressionListContext) {}

// EnterUnaryExpression is called when production unaryExpression is entered.
func (s *BaseCParserListener) EnterUnaryExpression(ctx *UnaryExpressionContext) {}

// ExitUnaryExpression is called when production unaryExpression is exited.
func (s *BaseCParserListener) ExitUnaryExpression(ctx *UnaryExpressionContext) {}

// EnterCastExpression is called when production castExpression is entered.
func (s *BaseCParserListener) EnterCastExpression(ctx *CastExpressionContext) {}

// ExitCastExpression is called when production castExpression is exited.
func (s *BaseCParserListener) ExitCastExpression(ctx *CastExpressionContext) {}

// EnterMultiplicativeExpression is called when production multiplicativeExpression is entered.
func (s *BaseCParserListener) EnterMultiplicativeExpression(ctx *MultiplicativeExpressionContext) {}

// ExitMultiplicativeExpression is called when production multiplicativeExpression is exited.
func (s *BaseCParserListener) ExitMultiplicativeExpression(ctx *MultiplicativeExpressionContext) {}

// EnterAdditiveExpression is called when production additiveExpression is entered.
func (s *BaseCParserListener) EnterAdditiveExpression(ctx *AdditiveExpressionContext) {}

// ExitAdditiveExpression is called when production additiveExpression is exited.
func (s *BaseCParserListener) ExitAdditiveExpression(ctx *AdditiveExpressionContext) {}

// EnterShiftExpression is called when production shiftExpression is entered.
func (s *BaseCParserListener) EnterShiftExpression(ctx *ShiftExpressionContext) {}

// ExitShiftExpression is called when production shiftExpression is exited.
func (s *BaseCParserListener) ExitShiftExpression(ctx *ShiftExpressionContext) {}

// EnterRelationalExpression is called when production relationalExpression is entered.
func (s *BaseCParserListener) EnterRelationalExpression(ctx *RelationalExpressionContext) {}

// ExitRelationalExpression is called when production relationalExpression is exited.
func (s *BaseCParserListener) ExitRelationalExpression(ctx *RelationalExpressionContext) {}

// EnterEqualityExpression is called when production equalityExpression is entered.
func (s *BaseCParserListener) EnterEqualityExpression(ctx *EqualityExpressionContext) {}

// ExitEqualityExpression is called when production equalityExpression is exited.
func (s *BaseCParserListener) ExitEqualityExpression(ctx *EqualityExpressionContext) {}

// EnterAndExpression is called when production andExpression is entered.
func (s *BaseCParserListener) EnterAndExpression(ctx *AndExpressionContext) {}

// ExitAndExpression is called when production andExpression is exited.
func (s *BaseCParserListener) ExitAndExpression(ctx *AndExpressionContext) {}

// EnterExclusiveOrExpression is called when production exclusiveOrExpression is entered.
func (s *BaseCParserListener) EnterExclusiveOrExpression(ctx *ExclusiveOrExpressionContext) {}

// ExitExclusiveOrExpression is called when production exclusiveOrExpression is exited.
func (s *BaseCParserListener) ExitExclusiveOrExpression(ctx *ExclusiveOrExpressionContext) {}

// EnterInclusiveOrExpression is called when production inclusiveOrExpression is entered.
func (s *BaseCParserListener) EnterInclusiveOrExpression(ctx *InclusiveOrExpressionContext) {}

// ExitInclusiveOrExpression is called when production inclusiveOrExpression is exited.
func (s *BaseCParserListener) ExitInclusiveOrExpression(ctx *InclusiveOrExpressionContext) {}

// EnterLogicalAndExpression is called when production logicalAndExpression is entered.
func (s *BaseCParserListener) EnterLogicalAndExpression(ctx *LogicalAndExpressionContext) {}

// ExitLogicalAndExpression is called when production logicalAndExpression is exited.
func (s *BaseCParserListener) ExitLogicalAndExpression(ctx *LogicalAndExpressionContext) {}

// EnterLogicalOrExpression is called when production logicalOrExpression is entered.
func (s *BaseCParserListener) EnterLogicalOrExpression(ctx *LogicalOrExpressionContext) {}

// ExitLogicalOrExpression is called when production logicalOrExpression is exited.
func (s *BaseCParserListener) ExitLogicalOrExpression(ctx *LogicalOrExpressionContext) {}

// EnterConditionalExpression is called when production conditionalExpression is entered.
func (s *BaseCParserListener) EnterConditionalExpression(ctx *ConditionalExpressionContext) {}

// ExitConditionalExpression is called when production conditionalExpression is exited.
func (s *BaseCParserListener) ExitConditionalExpression(ctx *ConditionalExpressionContext) {}

// EnterAssignmentExpression is called when production assignmentExpression is entered.
func (s *BaseCParserListener) EnterAssignmentExpression(ctx *AssignmentExpressionContext) {}

// ExitAssignmentExpression is called when production assignmentExpression is exited.
func (s *BaseCParserListener) ExitAssignmentExpression(ctx *AssignmentExpressionContext) {}

// EnterExpression is called when production expression is entered.
func (s *BaseCParserListener) EnterExpression(ctx *ExpressionContext) {}

// ExitExpression is called when production expression is exited.
func (s *BaseCParserListener) ExitExpression(ctx *ExpressionContext) {}

// EnterConstantExpression is called when production constantExpression is entered.
func (s *BaseCParserListener) EnterConstantExpression(ctx *ConstantExpressionContext) {}

// ExitConstantExpression is called when production constantExpression is exited.
func (s *BaseCParserListener) ExitConstantExpression(ctx *ConstantExpressionContext) {}

// EnterDeclaration is called when production declaration is entered.
func (s *BaseCParserListener) EnterDeclaration(ctx *DeclarationContext) {}

// ExitDeclaration is called when production declaration is exited.
func (s *BaseCParserListener) ExitDeclaration(ctx *DeclarationContext) {}

// EnterDeclarationSpecifiers is called when production declarationSpecifiers is entered.
func (s *BaseCParserListener) EnterDeclarationSpecifiers(ctx *DeclarationSpecifiersContext) {}

// ExitDeclarationSpecifiers is called when production declarationSpecifiers is exited.
func (s *BaseCParserListener) ExitDeclarationSpecifiers(ctx *DeclarationSpecifiersContext) {}

// EnterDeclarationSpecifier is called when production declarationSpecifier is entered.
func (s *BaseCParserListener) EnterDeclarationSpecifier(ctx *DeclarationSpecifierContext) {}

// ExitDeclarationSpecifier is called when production declarationSpecifier is exited.
func (s *BaseCParserListener) ExitDeclarationSpecifier(ctx *DeclarationSpecifierContext) {}

// EnterInitDeclaratorList is called when production initDeclaratorList is entered.
func (s *BaseCParserListener) EnterInitDeclaratorList(ctx *InitDeclaratorListContext) {}

// ExitInitDeclaratorList is called when production initDeclaratorList is exited.
func (s *BaseCParserListener) ExitInitDeclaratorList(ctx *InitDeclaratorListContext) {}

// EnterInitDeclarator is called when production initDeclarator is entered.
func (s *BaseCParserListener) EnterInitDeclarator(ctx *InitDeclaratorContext) {}

// ExitInitDeclarator is called when production initDeclarator is exited.
func (s *BaseCParserListener) ExitInitDeclarator(ctx *InitDeclaratorContext) {}

// EnterAttributeDeclaration is called when production attributeDeclaration is entered.
func (s *BaseCParserListener) EnterAttributeDeclaration(ctx *AttributeDeclarationContext) {}

// ExitAttributeDeclaration is called when production attributeDeclaration is exited.
func (s *BaseCParserListener) ExitAttributeDeclaration(ctx *AttributeDeclarationContext) {}

// EnterStorageClassSpecifier is called when production storageClassSpecifier is entered.
func (s *BaseCParserListener) EnterStorageClassSpecifier(ctx *StorageClassSpecifierContext) {}

// ExitStorageClassSpecifier is called when production storageClassSpecifier is exited.
func (s *BaseCParserListener) ExitStorageClassSpecifier(ctx *StorageClassSpecifierContext) {}

// EnterTypeSpecifier is called when production typeSpecifier is entered.
func (s *BaseCParserListener) EnterTypeSpecifier(ctx *TypeSpecifierContext) {}

// ExitTypeSpecifier is called when production typeSpecifier is exited.
func (s *BaseCParserListener) ExitTypeSpecifier(ctx *TypeSpecifierContext) {}

// EnterStructOrUnionSpecifier is called when production structOrUnionSpecifier is entered.
func (s *BaseCParserListener) EnterStructOrUnionSpecifier(ctx *StructOrUnionSpecifierContext) {}

// ExitStructOrUnionSpecifier is called when production structOrUnionSpecifier is exited.
func (s *BaseCParserListener) ExitStructOrUnionSpecifier(ctx *StructOrUnionSpecifierContext) {}

// EnterStructOrUnion is called when production structOrUnion is entered.
func (s *BaseCParserListener) EnterStructOrUnion(ctx *StructOrUnionContext) {}

// ExitStructOrUnion is called when production structOrUnion is exited.
func (s *BaseCParserListener) ExitStructOrUnion(ctx *StructOrUnionContext) {}

// EnterMemberDeclarationList is called when production memberDeclarationList is entered.
func (s *BaseCParserListener) EnterMemberDeclarationList(ctx *MemberDeclarationListContext) {}

// ExitMemberDeclarationList is called when production memberDeclarationList is exited.
func (s *BaseCParserListener) ExitMemberDeclarationList(ctx *MemberDeclarationListContext) {}

// EnterMemberDeclaration is called when production memberDeclaration is entered.
func (s *BaseCParserListener) EnterMemberDeclaration(ctx *MemberDeclarationContext) {}

// ExitMemberDeclaration is called when production memberDeclaration is exited.
func (s *BaseCParserListener) ExitMemberDeclaration(ctx *MemberDeclarationContext) {}

// EnterSpecifierQualifierList is called when production specifierQualifierList is entered.
func (s *BaseCParserListener) EnterSpecifierQualifierList(ctx *SpecifierQualifierListContext) {}

// ExitSpecifierQualifierList is called when production specifierQualifierList is exited.
func (s *BaseCParserListener) ExitSpecifierQualifierList(ctx *SpecifierQualifierListContext) {}

// EnterTypeSpecifierQualifier is called when production typeSpecifierQualifier is entered.
func (s *BaseCParserListener) EnterTypeSpecifierQualifier(ctx *TypeSpecifierQualifierContext) {}

// ExitTypeSpecifierQualifier is called when production typeSpecifierQualifier is exited.
func (s *BaseCParserListener) ExitTypeSpecifierQualifier(ctx *TypeSpecifierQualifierContext) {}

// EnterMemberDeclaratorList is called when production memberDeclaratorList is entered.
func (s *BaseCParserListener) EnterMemberDeclaratorList(ctx *MemberDeclaratorListContext) {}

// ExitMemberDeclaratorList is called when production memberDeclaratorList is exited.
func (s *BaseCParserListener) ExitMemberDeclaratorList(ctx *MemberDeclaratorListContext) {}

// EnterMemberDeclarator is called when production memberDeclarator is entered.
func (s *BaseCParserListener) EnterMemberDeclarator(ctx *MemberDeclaratorContext) {}

// ExitMemberDeclarator is called when production memberDeclarator is exited.
func (s *BaseCParserListener) ExitMemberDeclarator(ctx *MemberDeclaratorContext) {}

// EnterEnumSpecifier is called when production enumSpecifier is entered.
func (s *BaseCParserListener) EnterEnumSpecifier(ctx *EnumSpecifierContext) {}

// ExitEnumSpecifier is called when production enumSpecifier is exited.
func (s *BaseCParserListener) ExitEnumSpecifier(ctx *EnumSpecifierContext) {}

// EnterEnumeratorList is called when production enumeratorList is entered.
func (s *BaseCParserListener) EnterEnumeratorList(ctx *EnumeratorListContext) {}

// ExitEnumeratorList is called when production enumeratorList is exited.
func (s *BaseCParserListener) ExitEnumeratorList(ctx *EnumeratorListContext) {}

// EnterEnumerator is called when production enumerator is entered.
func (s *BaseCParserListener) EnterEnumerator(ctx *EnumeratorContext) {}

// ExitEnumerator is called when production enumerator is exited.
func (s *BaseCParserListener) ExitEnumerator(ctx *EnumeratorContext) {}

// EnterEnumTypeSpecifier is called when production enumTypeSpecifier is entered.
func (s *BaseCParserListener) EnterEnumTypeSpecifier(ctx *EnumTypeSpecifierContext) {}

// ExitEnumTypeSpecifier is called when production enumTypeSpecifier is exited.
func (s *BaseCParserListener) ExitEnumTypeSpecifier(ctx *EnumTypeSpecifierContext) {}

// EnterAtomicTypeSpecifier is called when production atomicTypeSpecifier is entered.
func (s *BaseCParserListener) EnterAtomicTypeSpecifier(ctx *AtomicTypeSpecifierContext) {}

// ExitAtomicTypeSpecifier is called when production atomicTypeSpecifier is exited.
func (s *BaseCParserListener) ExitAtomicTypeSpecifier(ctx *AtomicTypeSpecifierContext) {}

// EnterTypeofSpecifier is called when production typeofSpecifier is entered.
func (s *BaseCParserListener) EnterTypeofSpecifier(ctx *TypeofSpecifierContext) {}

// ExitTypeofSpecifier is called when production typeofSpecifier is exited.
func (s *BaseCParserListener) ExitTypeofSpecifier(ctx *TypeofSpecifierContext) {}

// EnterTypeofSpecifierArgument is called when production typeofSpecifierArgument is entered.
func (s *BaseCParserListener) EnterTypeofSpecifierArgument(ctx *TypeofSpecifierArgumentContext) {}

// ExitTypeofSpecifierArgument is called when production typeofSpecifierArgument is exited.
func (s *BaseCParserListener) ExitTypeofSpecifierArgument(ctx *TypeofSpecifierArgumentContext) {}

// EnterTypeQualifier is called when production typeQualifier is entered.
func (s *BaseCParserListener) EnterTypeQualifier(ctx *TypeQualifierContext) {}

// ExitTypeQualifier is called when production typeQualifier is exited.
func (s *BaseCParserListener) ExitTypeQualifier(ctx *TypeQualifierContext) {}

// EnterFunctionSpecifier is called when production functionSpecifier is entered.
func (s *BaseCParserListener) EnterFunctionSpecifier(ctx *FunctionSpecifierContext) {}

// ExitFunctionSpecifier is called when production functionSpecifier is exited.
func (s *BaseCParserListener) ExitFunctionSpecifier(ctx *FunctionSpecifierContext) {}

// EnterAlignmentSpecifier is called when production alignmentSpecifier is entered.
func (s *BaseCParserListener) EnterAlignmentSpecifier(ctx *AlignmentSpecifierContext) {}

// ExitAlignmentSpecifier is called when production alignmentSpecifier is exited.
func (s *BaseCParserListener) ExitAlignmentSpecifier(ctx *AlignmentSpecifierContext) {}

// EnterDeclarator is called when production declarator is entered.
func (s *BaseCParserListener) EnterDeclarator(ctx *DeclaratorContext) {}

// ExitDeclarator is called when production declarator is exited.
func (s *BaseCParserListener) ExitDeclarator(ctx *DeclaratorContext) {}

// EnterDirectDeclarator is called when production directDeclarator is entered.
func (s *BaseCParserListener) EnterDirectDeclarator(ctx *DirectDeclaratorContext) {}

// ExitDirectDeclarator is called when production directDeclarator is exited.
func (s *BaseCParserListener) ExitDirectDeclarator(ctx *DirectDeclaratorContext) {}

// EnterPointer is called when production pointer is entered.
func (s *BaseCParserListener) EnterPointer(ctx *PointerContext) {}

// ExitPointer is called when production pointer is exited.
func (s *BaseCParserListener) ExitPointer(ctx *PointerContext) {}

// EnterTypeQualifierList is called when production typeQualifierList is entered.
func (s *BaseCParserListener) EnterTypeQualifierList(ctx *TypeQualifierListContext) {}

// ExitTypeQualifierList is called when production typeQualifierList is exited.
func (s *BaseCParserListener) ExitTypeQualifierList(ctx *TypeQualifierListContext) {}

// EnterParameterTypeList is called when production parameterTypeList is entered.
func (s *BaseCParserListener) EnterParameterTypeList(ctx *ParameterTypeListContext) {}

// ExitParameterTypeList is called when production parameterTypeList is exited.
func (s *BaseCParserListener) ExitParameterTypeList(ctx *ParameterTypeListContext) {}

// EnterParameterList is called when production parameterList is entered.
func (s *BaseCParserListener) EnterParameterList(ctx *ParameterListContext) {}

// ExitParameterList is called when production parameterList is exited.
func (s *BaseCParserListener) ExitParameterList(ctx *ParameterListContext) {}

// EnterParameterDeclaration is called when production parameterDeclaration is entered.
func (s *BaseCParserListener) EnterParameterDeclaration(ctx *ParameterDeclarationContext) {}

// ExitParameterDeclaration is called when production parameterDeclaration is exited.
func (s *BaseCParserListener) ExitParameterDeclaration(ctx *ParameterDeclarationContext) {}

// EnterTypeName is called when production typeName is entered.
func (s *BaseCParserListener) EnterTypeName(ctx *TypeNameContext) {}

// ExitTypeName is called when production typeName is exited.
func (s *BaseCParserListener) ExitTypeName(ctx *TypeNameContext) {}

// EnterAbstractDeclarator is called when production abstractDeclarator is entered.
func (s *BaseCParserListener) EnterAbstractDeclarator(ctx *AbstractDeclaratorContext) {}

// ExitAbstractDeclarator is called when production abstractDeclarator is exited.
func (s *BaseCParserListener) ExitAbstractDeclarator(ctx *AbstractDeclaratorContext) {}

// EnterDirectAbstractDeclarator is called when production directAbstractDeclarator is entered.
func (s *BaseCParserListener) EnterDirectAbstractDeclarator(ctx *DirectAbstractDeclaratorContext) {}

// ExitDirectAbstractDeclarator is called when production directAbstractDeclarator is exited.
func (s *BaseCParserListener) ExitDirectAbstractDeclarator(ctx *DirectAbstractDeclaratorContext) {}

// EnterTypedefName is called when production typedefName is entered.
func (s *BaseCParserListener) EnterTypedefName(ctx *TypedefNameContext) {}

// ExitTypedefName is called when production typedefName is exited.
func (s *BaseCParserListener) ExitTypedefName(ctx *TypedefNameContext) {}

// EnterInitializer is called when production initializer is entered.
func (s *BaseCParserListener) EnterInitializer(ctx *InitializerContext) {}

// ExitInitializer is called when production initializer is exited.
func (s *BaseCParserListener) ExitInitializer(ctx *InitializerContext) {}

// EnterInitializerList is called when production initializerList is entered.
func (s *BaseCParserListener) EnterInitializerList(ctx *InitializerListContext) {}

// ExitInitializerList is called when production initializerList is exited.
func (s *BaseCParserListener) ExitInitializerList(ctx *InitializerListContext) {}

// EnterDesignation is called when production designation is entered.
func (s *BaseCParserListener) EnterDesignation(ctx *DesignationContext) {}

// ExitDesignation is called when production designation is exited.
func (s *BaseCParserListener) ExitDesignation(ctx *DesignationContext) {}

// EnterDesignatorList is called when production designatorList is entered.
func (s *BaseCParserListener) EnterDesignatorList(ctx *DesignatorListContext) {}

// ExitDesignatorList is called when production designatorList is exited.
func (s *BaseCParserListener) ExitDesignatorList(ctx *DesignatorListContext) {}

// EnterDesignator is called when production designator is entered.
func (s *BaseCParserListener) EnterDesignator(ctx *DesignatorContext) {}

// ExitDesignator is called when production designator is exited.
func (s *BaseCParserListener) ExitDesignator(ctx *DesignatorContext) {}

// EnterStaticAssertDeclaration is called when production staticAssertDeclaration is entered.
func (s *BaseCParserListener) EnterStaticAssertDeclaration(ctx *StaticAssertDeclarationContext) {}

// ExitStaticAssertDeclaration is called when production staticAssertDeclaration is exited.
func (s *BaseCParserListener) ExitStaticAssertDeclaration(ctx *StaticAssertDeclarationContext) {}

// EnterAttributeSpecifierSequence is called when production attributeSpecifierSequence is entered.
func (s *BaseCParserListener) EnterAttributeSpecifierSequence(ctx *AttributeSpecifierSequenceContext) {
}

// ExitAttributeSpecifierSequence is called when production attributeSpecifierSequence is exited.
func (s *BaseCParserListener) ExitAttributeSpecifierSequence(ctx *AttributeSpecifierSequenceContext) {
}

// EnterAttributeSpecifier is called when production attributeSpecifier is entered.
func (s *BaseCParserListener) EnterAttributeSpecifier(ctx *AttributeSpecifierContext) {}

// ExitAttributeSpecifier is called when production attributeSpecifier is exited.
func (s *BaseCParserListener) ExitAttributeSpecifier(ctx *AttributeSpecifierContext) {}

// EnterAttributeList is called when production attributeList is entered.
func (s *BaseCParserListener) EnterAttributeList(ctx *AttributeListContext) {}

// ExitAttributeList is called when production attributeList is exited.
func (s *BaseCParserListener) ExitAttributeList(ctx *AttributeListContext) {}

// EnterAttribute is called when production attribute is entered.
func (s *BaseCParserListener) EnterAttribute(ctx *AttributeContext) {}

// ExitAttribute is called when production attribute is exited.
func (s *BaseCParserListener) ExitAttribute(ctx *AttributeContext) {}

// EnterAttributeToken is called when production attributeToken is entered.
func (s *BaseCParserListener) EnterAttributeToken(ctx *AttributeTokenContext) {}

// ExitAttributeToken is called when production attributeToken is exited.
func (s *BaseCParserListener) ExitAttributeToken(ctx *AttributeTokenContext) {}

// EnterAttributeArgumentClause is called when production attributeArgumentClause is entered.
func (s *BaseCParserListener) EnterAttributeArgumentClause(ctx *AttributeArgumentClauseContext) {}

// ExitAttributeArgumentClause is called when production attributeArgumentClause is exited.
func (s *BaseCParserListener) ExitAttributeArgumentClause(ctx *AttributeArgumentClauseContext) {}

// EnterBalancedTokenSequence is called when production balancedTokenSequence is entered.
func (s *BaseCParserListener) EnterBalancedTokenSequence(ctx *BalancedTokenSequenceContext) {}

// ExitBalancedTokenSequence is called when production balancedTokenSequence is exited.
func (s *BaseCParserListener) ExitBalancedTokenSequence(ctx *BalancedTokenSequenceContext) {}

// EnterBalancedToken is called when production balancedToken is entered.
func (s *BaseCParserListener) EnterBalancedToken(ctx *BalancedTokenContext) {}

// ExitBalancedToken is called when production balancedToken is exited.
func (s *BaseCParserListener) ExitBalancedToken(ctx *BalancedTokenContext) {}

// EnterStatement is called when production statement is entered.
func (s *BaseCParserListener) EnterStatement(ctx *StatementContext) {}

// ExitStatement is called when production statement is exited.
func (s *BaseCParserListener) ExitStatement(ctx *StatementContext) {}

// EnterLabeledStatement is called when production labeledStatement is entered.
func (s *BaseCParserListener) EnterLabeledStatement(ctx *LabeledStatementContext) {}

// ExitLabeledStatement is called when production labeledStatement is exited.
func (s *BaseCParserListener) ExitLabeledStatement(ctx *LabeledStatementContext) {}

// EnterCompoundStatement is called when production compoundStatement is entered.
func (s *BaseCParserListener) EnterCompoundStatement(ctx *CompoundStatementContext) {}

// ExitCompoundStatement is called when production compoundStatement is exited.
func (s *BaseCParserListener) ExitCompoundStatement(ctx *CompoundStatementContext) {}

// EnterBlockItemList is called when production blockItemList is entered.
func (s *BaseCParserListener) EnterBlockItemList(ctx *BlockItemListContext) {}

// ExitBlockItemList is called when production blockItemList is exited.
func (s *BaseCParserListener) ExitBlockItemList(ctx *BlockItemListContext) {}

// EnterBlockItem is called when production blockItem is entered.
func (s *BaseCParserListener) EnterBlockItem(ctx *BlockItemContext) {}

// ExitBlockItem is called when production blockItem is exited.
func (s *BaseCParserListener) ExitBlockItem(ctx *BlockItemContext) {}

// EnterExpressionStatement is called when production expressionStatement is entered.
func (s *BaseCParserListener) EnterExpressionStatement(ctx *ExpressionStatementContext) {}

// ExitExpressionStatement is called when production expressionStatement is exited.
func (s *BaseCParserListener) ExitExpressionStatement(ctx *ExpressionStatementContext) {}

// EnterSelectionStatement is called when production selectionStatement is entered.
func (s *BaseCParserListener) EnterSelectionStatement(ctx *SelectionStatementContext) {}

// ExitSelectionStatement is called when production selectionStatement is exited.
func (s *BaseCParserListener) ExitSelectionStatement(ctx *SelectionStatementContext) {}

// EnterIterationStatement is called when production iterationStatement is entered.
func (s *BaseCParserListener) EnterIterationStatement(ctx *IterationStatementContext) {}

// ExitIterationStatement is called when production iterationStatement is exited.
func (s *BaseCParserListener) ExitIterationStatement(ctx *IterationStatementContext) {}

// EnterForCondition is called when production forCondition is entered.
func (s *BaseCParserListener) EnterForCondition(ctx *ForConditionContext) {}

// ExitForCondition is called when production forCondition is exited.
func (s *BaseCParserListener) ExitForCondition(ctx *ForConditionContext) {}

// EnterForDeclaration is called when production forDeclaration is entered.
func (s *BaseCParserListener) EnterForDeclaration(ctx *ForDeclarationContext) {}

// ExitForDeclaration is called when production forDeclaration is exited.
func (s *BaseCParserListener) ExitForDeclaration(ctx *ForDeclarationContext) {}

// EnterForExpression is called when production forExpression is entered.
func (s *BaseCParserListener) EnterForExpression(ctx *ForExpressionContext) {}

// ExitForExpression is called when production forExpression is exited.
func (s *BaseCParserListener) ExitForExpression(ctx *ForExpressionContext) {}

// EnterJumpStatement is called when production jumpStatement is entered.
func (s *BaseCParserListener) EnterJumpStatement(ctx *JumpStatementContext) {}

// ExitJumpStatement is called when production jumpStatement is exited.
func (s *BaseCParserListener) ExitJumpStatement(ctx *JumpStatementContext) {}

// EnterTranslationUnit is called when production translationUnit is entered.
func (s *BaseCParserListener) EnterTranslationUnit(ctx *TranslationUnitContext) {}

// ExitTranslationUnit is called when production translationUnit is exited.
func (s *BaseCParserListener) ExitTranslationUnit(ctx *TranslationUnitContext) {}

// EnterExternalDeclaration is called when production externalDeclaration is entered.
func (s *BaseCParserListener) EnterExternalDeclaration(ctx *ExternalDeclarationContext) {}

// ExitExternalDeclaration is called when production externalDeclaration is exited.
func (s *BaseCParserListener) ExitExternalDeclaration(ctx *ExternalDeclarationContext) {}

// EnterFunctionDefinition is called when production functionDefinition is entered.
func (s *BaseCParserListener) EnterFunctionDefinition(ctx *FunctionDefinitionContext) {}

// ExitFunctionDefinition is called when production functionDefinition is exited.
func (s *BaseCParserListener) ExitFunctionDefinition(ctx *FunctionDefinitionContext) {}

// EnterDeclarationList is called when production declarationList is entered.
func (s *BaseCParserListener) EnterDeclarationList(ctx *DeclarationListContext) {}

// ExitDeclarationList is called when production declarationList is exited.
func (s *BaseCParserListener) ExitDeclarationList(ctx *DeclarationListContext) {}

// EnterFunctionBody is called when production functionBody is entered.
func (s *BaseCParserListener) EnterFunctionBody(ctx *FunctionBodyContext) {}

// ExitFunctionBody is called when production functionBody is exited.
func (s *BaseCParserListener) ExitFunctionBody(ctx *FunctionBodyContext) {}

// EnterIdentifierList is called when production identifierList is entered.
func (s *BaseCParserListener) EnterIdentifierList(ctx *IdentifierListContext) {}

// ExitIdentifierList is called when production identifierList is exited.
func (s *BaseCParserListener) ExitIdentifierList(ctx *IdentifierListContext) {}

// EnterGnuArrayDesignator is called when production gnuArrayDesignator is entered.
func (s *BaseCParserListener) EnterGnuArrayDesignator(ctx *GnuArrayDesignatorContext) {}

// ExitGnuArrayDesignator is called when production gnuArrayDesignator is exited.
func (s *BaseCParserListener) ExitGnuArrayDesignator(ctx *GnuArrayDesignatorContext) {}

// EnterGnuIdentifier is called when production gnuIdentifier is entered.
func (s *BaseCParserListener) EnterGnuIdentifier(ctx *GnuIdentifierContext) {}

// ExitGnuIdentifier is called when production gnuIdentifier is exited.
func (s *BaseCParserListener) ExitGnuIdentifier(ctx *GnuIdentifierContext) {}

// EnterAsmArgument is called when production asmArgument is entered.
func (s *BaseCParserListener) EnterAsmArgument(ctx *AsmArgumentContext) {}

// ExitAsmArgument is called when production asmArgument is exited.
func (s *BaseCParserListener) ExitAsmArgument(ctx *AsmArgumentContext) {}

// EnterAsmClobbers is called when production asmClobbers is entered.
func (s *BaseCParserListener) EnterAsmClobbers(ctx *AsmClobbersContext) {}

// ExitAsmClobbers is called when production asmClobbers is exited.
func (s *BaseCParserListener) ExitAsmClobbers(ctx *AsmClobbersContext) {}

// EnterAsmDefinition is called when production asmDefinition is entered.
func (s *BaseCParserListener) EnterAsmDefinition(ctx *AsmDefinitionContext) {}

// ExitAsmDefinition is called when production asmDefinition is exited.
func (s *BaseCParserListener) ExitAsmDefinition(ctx *AsmDefinitionContext) {}

// EnterAsm_ is called when production asm_ is entered.
func (s *BaseCParserListener) EnterAsm_(ctx *Asm_Context) {}

// ExitAsm_ is called when production asm_ is exited.
func (s *BaseCParserListener) ExitAsm_(ctx *Asm_Context) {}

// EnterToplevelAsmArgument is called when production toplevelAsmArgument is entered.
func (s *BaseCParserListener) EnterToplevelAsmArgument(ctx *ToplevelAsmArgumentContext) {}

// ExitToplevelAsmArgument is called when production toplevelAsmArgument is exited.
func (s *BaseCParserListener) ExitToplevelAsmArgument(ctx *ToplevelAsmArgumentContext) {}

// EnterAsmOperand is called when production asmOperand is entered.
func (s *BaseCParserListener) EnterAsmOperand(ctx *AsmOperandContext) {}

// ExitAsmOperand is called when production asmOperand is exited.
func (s *BaseCParserListener) ExitAsmOperand(ctx *AsmOperandContext) {}

// EnterAsmOperands is called when production asmOperands is entered.
func (s *BaseCParserListener) EnterAsmOperands(ctx *AsmOperandsContext) {}

// ExitAsmOperands is called when production asmOperands is exited.
func (s *BaseCParserListener) ExitAsmOperands(ctx *AsmOperandsContext) {}

// EnterAsmQualifier is called when production asmQualifier is entered.
func (s *BaseCParserListener) EnterAsmQualifier(ctx *AsmQualifierContext) {}

// ExitAsmQualifier is called when production asmQualifier is exited.
func (s *BaseCParserListener) ExitAsmQualifier(ctx *AsmQualifierContext) {}

// EnterVolatile_ is called when production volatile_ is entered.
func (s *BaseCParserListener) EnterVolatile_(ctx *Volatile_Context) {}

// ExitVolatile_ is called when production volatile_ is exited.
func (s *BaseCParserListener) ExitVolatile_(ctx *Volatile_Context) {}

// EnterAsmQualifierList is called when production asmQualifierList is entered.
func (s *BaseCParserListener) EnterAsmQualifierList(ctx *AsmQualifierListContext) {}

// ExitAsmQualifierList is called when production asmQualifierList is exited.
func (s *BaseCParserListener) ExitAsmQualifierList(ctx *AsmQualifierListContext) {}

// EnterAsmStatement is called when production asmStatement is entered.
func (s *BaseCParserListener) EnterAsmStatement(ctx *AsmStatementContext) {}

// ExitAsmStatement is called when production asmStatement is exited.
func (s *BaseCParserListener) ExitAsmStatement(ctx *AsmStatementContext) {}

// EnterAsmStringLiteral is called when production asmStringLiteral is entered.
func (s *BaseCParserListener) EnterAsmStringLiteral(ctx *AsmStringLiteralContext) {}

// ExitAsmStringLiteral is called when production asmStringLiteral is exited.
func (s *BaseCParserListener) ExitAsmStringLiteral(ctx *AsmStringLiteralContext) {}

// EnterGccDeclaratorExtension is called when production gccDeclaratorExtension is entered.
func (s *BaseCParserListener) EnterGccDeclaratorExtension(ctx *GccDeclaratorExtensionContext) {}

// ExitGccDeclaratorExtension is called when production gccDeclaratorExtension is exited.
func (s *BaseCParserListener) ExitGccDeclaratorExtension(ctx *GccDeclaratorExtensionContext) {}

// EnterGnuAttribute is called when production gnuAttribute is entered.
func (s *BaseCParserListener) EnterGnuAttribute(ctx *GnuAttributeContext) {}

// ExitGnuAttribute is called when production gnuAttribute is exited.
func (s *BaseCParserListener) ExitGnuAttribute(ctx *GnuAttributeContext) {}

// EnterGnuAttributeList is called when production gnuAttributeList is entered.
func (s *BaseCParserListener) EnterGnuAttributeList(ctx *GnuAttributeListContext) {}

// ExitGnuAttributeList is called when production gnuAttributeList is exited.
func (s *BaseCParserListener) ExitGnuAttributeList(ctx *GnuAttributeListContext) {}

// EnterGnuAttributes is called when production gnuAttributes is entered.
func (s *BaseCParserListener) EnterGnuAttributes(ctx *GnuAttributesContext) {}

// ExitGnuAttributes is called when production gnuAttributes is exited.
func (s *BaseCParserListener) ExitGnuAttributes(ctx *GnuAttributesContext) {}

// EnterGnuSingleAttribute is called when production gnuSingleAttribute is entered.
func (s *BaseCParserListener) EnterGnuSingleAttribute(ctx *GnuSingleAttributeContext) {}

// ExitGnuSingleAttribute is called when production gnuSingleAttribute is exited.
func (s *BaseCParserListener) ExitGnuSingleAttribute(ctx *GnuSingleAttributeContext) {}

// EnterSimpleAsmExpr is called when production simpleAsmExpr is entered.
func (s *BaseCParserListener) EnterSimpleAsmExpr(ctx *SimpleAsmExprContext) {}

// ExitSimpleAsmExpr is called when production simpleAsmExpr is exited.
func (s *BaseCParserListener) ExitSimpleAsmExpr(ctx *SimpleAsmExprContext) {}

// EnterVcSpecificModifer is called when production vcSpecificModifer is entered.
func (s *BaseCParserListener) EnterVcSpecificModifer(ctx *VcSpecificModiferContext) {}

// ExitVcSpecificModifer is called when production vcSpecificModifer is exited.
func (s *BaseCParserListener) ExitVcSpecificModifer(ctx *VcSpecificModiferContext) {}
