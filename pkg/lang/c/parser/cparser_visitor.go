// Code generated from CParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // CParser
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by CParser.
type CParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by CParser#compilationUnit.
	VisitCompilationUnit(ctx *CompilationUnitContext) interface{}

	// Visit a parse tree produced by CParser#constant.
	VisitConstant(ctx *ConstantContext) interface{}

	// Visit a parse tree produced by CParser#enumerationConstant.
	VisitEnumerationConstant(ctx *EnumerationConstantContext) interface{}

	// Visit a parse tree produced by CParser#predefinedConstant.
	VisitPredefinedConstant(ctx *PredefinedConstantContext) interface{}

	// Visit a parse tree produced by CParser#primaryExpression.
	VisitPrimaryExpression(ctx *PrimaryExpressionContext) interface{}

	// Visit a parse tree produced by CParser#exprList.
	VisitExprList(ctx *ExprListContext) interface{}

	// Visit a parse tree produced by CParser#genericSelection.
	VisitGenericSelection(ctx *GenericSelectionContext) interface{}

	// Visit a parse tree produced by CParser#genericAssocList.
	VisitGenericAssocList(ctx *GenericAssocListContext) interface{}

	// Visit a parse tree produced by CParser#genericAssociation.
	VisitGenericAssociation(ctx *GenericAssociationContext) interface{}

	// Visit a parse tree produced by CParser#postfixExpression.
	VisitPostfixExpression(ctx *PostfixExpressionContext) interface{}

	// Visit a parse tree produced by CParser#argumentExpressionList.
	VisitArgumentExpressionList(ctx *ArgumentExpressionListContext) interface{}

	// Visit a parse tree produced by CParser#unaryExpression.
	VisitUnaryExpression(ctx *UnaryExpressionContext) interface{}

	// Visit a parse tree produced by CParser#castExpression.
	VisitCastExpression(ctx *CastExpressionContext) interface{}

	// Visit a parse tree produced by CParser#multiplicativeExpression.
	VisitMultiplicativeExpression(ctx *MultiplicativeExpressionContext) interface{}

	// Visit a parse tree produced by CParser#additiveExpression.
	VisitAdditiveExpression(ctx *AdditiveExpressionContext) interface{}

	// Visit a parse tree produced by CParser#shiftExpression.
	VisitShiftExpression(ctx *ShiftExpressionContext) interface{}

	// Visit a parse tree produced by CParser#relationalExpression.
	VisitRelationalExpression(ctx *RelationalExpressionContext) interface{}

	// Visit a parse tree produced by CParser#equalityExpression.
	VisitEqualityExpression(ctx *EqualityExpressionContext) interface{}

	// Visit a parse tree produced by CParser#andExpression.
	VisitAndExpression(ctx *AndExpressionContext) interface{}

	// Visit a parse tree produced by CParser#exclusiveOrExpression.
	VisitExclusiveOrExpression(ctx *ExclusiveOrExpressionContext) interface{}

	// Visit a parse tree produced by CParser#inclusiveOrExpression.
	VisitInclusiveOrExpression(ctx *InclusiveOrExpressionContext) interface{}

	// Visit a parse tree produced by CParser#logicalAndExpression.
	VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{}

	// Visit a parse tree produced by CParser#logicalOrExpression.
	VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{}

	// Visit a parse tree produced by CParser#conditionalExpression.
	VisitConditionalExpression(ctx *ConditionalExpressionContext) interface{}

	// Visit a parse tree produced by CParser#assignmentExpression.
	VisitAssignmentExpression(ctx *AssignmentExpressionContext) interface{}

	// Visit a parse tree produced by CParser#expression.
	VisitExpression(ctx *ExpressionContext) interface{}

	// Visit a parse tree produced by CParser#constantExpression.
	VisitConstantExpression(ctx *ConstantExpressionContext) interface{}

	// Visit a parse tree produced by CParser#declaration.
	VisitDeclaration(ctx *DeclarationContext) interface{}

	// Visit a parse tree produced by CParser#declarationSpecifiers.
	VisitDeclarationSpecifiers(ctx *DeclarationSpecifiersContext) interface{}

	// Visit a parse tree produced by CParser#declarationSpecifier.
	VisitDeclarationSpecifier(ctx *DeclarationSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#initDeclaratorList.
	VisitInitDeclaratorList(ctx *InitDeclaratorListContext) interface{}

	// Visit a parse tree produced by CParser#initDeclarator.
	VisitInitDeclarator(ctx *InitDeclaratorContext) interface{}

	// Visit a parse tree produced by CParser#attributeDeclaration.
	VisitAttributeDeclaration(ctx *AttributeDeclarationContext) interface{}

	// Visit a parse tree produced by CParser#storageClassSpecifier.
	VisitStorageClassSpecifier(ctx *StorageClassSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#typeSpecifier.
	VisitTypeSpecifier(ctx *TypeSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#structOrUnionSpecifier.
	VisitStructOrUnionSpecifier(ctx *StructOrUnionSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#structOrUnion.
	VisitStructOrUnion(ctx *StructOrUnionContext) interface{}

	// Visit a parse tree produced by CParser#memberDeclarationList.
	VisitMemberDeclarationList(ctx *MemberDeclarationListContext) interface{}

	// Visit a parse tree produced by CParser#memberDeclaration.
	VisitMemberDeclaration(ctx *MemberDeclarationContext) interface{}

	// Visit a parse tree produced by CParser#specifierQualifierList.
	VisitSpecifierQualifierList(ctx *SpecifierQualifierListContext) interface{}

	// Visit a parse tree produced by CParser#typeSpecifierQualifier.
	VisitTypeSpecifierQualifier(ctx *TypeSpecifierQualifierContext) interface{}

	// Visit a parse tree produced by CParser#memberDeclaratorList.
	VisitMemberDeclaratorList(ctx *MemberDeclaratorListContext) interface{}

	// Visit a parse tree produced by CParser#memberDeclarator.
	VisitMemberDeclarator(ctx *MemberDeclaratorContext) interface{}

	// Visit a parse tree produced by CParser#enumSpecifier.
	VisitEnumSpecifier(ctx *EnumSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#enumeratorList.
	VisitEnumeratorList(ctx *EnumeratorListContext) interface{}

	// Visit a parse tree produced by CParser#enumerator.
	VisitEnumerator(ctx *EnumeratorContext) interface{}

	// Visit a parse tree produced by CParser#enumTypeSpecifier.
	VisitEnumTypeSpecifier(ctx *EnumTypeSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#atomicTypeSpecifier.
	VisitAtomicTypeSpecifier(ctx *AtomicTypeSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#typeofSpecifier.
	VisitTypeofSpecifier(ctx *TypeofSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#typeofSpecifierArgument.
	VisitTypeofSpecifierArgument(ctx *TypeofSpecifierArgumentContext) interface{}

	// Visit a parse tree produced by CParser#typeQualifier.
	VisitTypeQualifier(ctx *TypeQualifierContext) interface{}

	// Visit a parse tree produced by CParser#functionSpecifier.
	VisitFunctionSpecifier(ctx *FunctionSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#alignmentSpecifier.
	VisitAlignmentSpecifier(ctx *AlignmentSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#declarator.
	VisitDeclarator(ctx *DeclaratorContext) interface{}

	// Visit a parse tree produced by CParser#directDeclarator.
	VisitDirectDeclarator(ctx *DirectDeclaratorContext) interface{}

	// Visit a parse tree produced by CParser#pointer.
	VisitPointer(ctx *PointerContext) interface{}

	// Visit a parse tree produced by CParser#typeQualifierList.
	VisitTypeQualifierList(ctx *TypeQualifierListContext) interface{}

	// Visit a parse tree produced by CParser#parameterTypeList.
	VisitParameterTypeList(ctx *ParameterTypeListContext) interface{}

	// Visit a parse tree produced by CParser#parameterList.
	VisitParameterList(ctx *ParameterListContext) interface{}

	// Visit a parse tree produced by CParser#parameterDeclaration.
	VisitParameterDeclaration(ctx *ParameterDeclarationContext) interface{}

	// Visit a parse tree produced by CParser#typeName.
	VisitTypeName(ctx *TypeNameContext) interface{}

	// Visit a parse tree produced by CParser#abstractDeclarator.
	VisitAbstractDeclarator(ctx *AbstractDeclaratorContext) interface{}

	// Visit a parse tree produced by CParser#directAbstractDeclarator.
	VisitDirectAbstractDeclarator(ctx *DirectAbstractDeclaratorContext) interface{}

	// Visit a parse tree produced by CParser#typedefName.
	VisitTypedefName(ctx *TypedefNameContext) interface{}

	// Visit a parse tree produced by CParser#initializer.
	VisitInitializer(ctx *InitializerContext) interface{}

	// Visit a parse tree produced by CParser#initializerList.
	VisitInitializerList(ctx *InitializerListContext) interface{}

	// Visit a parse tree produced by CParser#designation.
	VisitDesignation(ctx *DesignationContext) interface{}

	// Visit a parse tree produced by CParser#designatorList.
	VisitDesignatorList(ctx *DesignatorListContext) interface{}

	// Visit a parse tree produced by CParser#designator.
	VisitDesignator(ctx *DesignatorContext) interface{}

	// Visit a parse tree produced by CParser#staticAssertDeclaration.
	VisitStaticAssertDeclaration(ctx *StaticAssertDeclarationContext) interface{}

	// Visit a parse tree produced by CParser#attributeSpecifierSequence.
	VisitAttributeSpecifierSequence(ctx *AttributeSpecifierSequenceContext) interface{}

	// Visit a parse tree produced by CParser#attributeSpecifier.
	VisitAttributeSpecifier(ctx *AttributeSpecifierContext) interface{}

	// Visit a parse tree produced by CParser#attributeList.
	VisitAttributeList(ctx *AttributeListContext) interface{}

	// Visit a parse tree produced by CParser#attribute.
	VisitAttribute(ctx *AttributeContext) interface{}

	// Visit a parse tree produced by CParser#attributeToken.
	VisitAttributeToken(ctx *AttributeTokenContext) interface{}

	// Visit a parse tree produced by CParser#attributeArgumentClause.
	VisitAttributeArgumentClause(ctx *AttributeArgumentClauseContext) interface{}

	// Visit a parse tree produced by CParser#balancedTokenSequence.
	VisitBalancedTokenSequence(ctx *BalancedTokenSequenceContext) interface{}

	// Visit a parse tree produced by CParser#balancedToken.
	VisitBalancedToken(ctx *BalancedTokenContext) interface{}

	// Visit a parse tree produced by CParser#statement.
	VisitStatement(ctx *StatementContext) interface{}

	// Visit a parse tree produced by CParser#labeledStatement.
	VisitLabeledStatement(ctx *LabeledStatementContext) interface{}

	// Visit a parse tree produced by CParser#compoundStatement.
	VisitCompoundStatement(ctx *CompoundStatementContext) interface{}

	// Visit a parse tree produced by CParser#blockItemList.
	VisitBlockItemList(ctx *BlockItemListContext) interface{}

	// Visit a parse tree produced by CParser#blockItem.
	VisitBlockItem(ctx *BlockItemContext) interface{}

	// Visit a parse tree produced by CParser#expressionStatement.
	VisitExpressionStatement(ctx *ExpressionStatementContext) interface{}

	// Visit a parse tree produced by CParser#selectionStatement.
	VisitSelectionStatement(ctx *SelectionStatementContext) interface{}

	// Visit a parse tree produced by CParser#iterationStatement.
	VisitIterationStatement(ctx *IterationStatementContext) interface{}

	// Visit a parse tree produced by CParser#forCondition.
	VisitForCondition(ctx *ForConditionContext) interface{}

	// Visit a parse tree produced by CParser#forDeclaration.
	VisitForDeclaration(ctx *ForDeclarationContext) interface{}

	// Visit a parse tree produced by CParser#forExpression.
	VisitForExpression(ctx *ForExpressionContext) interface{}

	// Visit a parse tree produced by CParser#jumpStatement.
	VisitJumpStatement(ctx *JumpStatementContext) interface{}

	// Visit a parse tree produced by CParser#translationUnit.
	VisitTranslationUnit(ctx *TranslationUnitContext) interface{}

	// Visit a parse tree produced by CParser#externalDeclaration.
	VisitExternalDeclaration(ctx *ExternalDeclarationContext) interface{}

	// Visit a parse tree produced by CParser#functionDefinition.
	VisitFunctionDefinition(ctx *FunctionDefinitionContext) interface{}

	// Visit a parse tree produced by CParser#declarationList.
	VisitDeclarationList(ctx *DeclarationListContext) interface{}

	// Visit a parse tree produced by CParser#functionBody.
	VisitFunctionBody(ctx *FunctionBodyContext) interface{}

	// Visit a parse tree produced by CParser#identifierList.
	VisitIdentifierList(ctx *IdentifierListContext) interface{}

	// Visit a parse tree produced by CParser#gnuArrayDesignator.
	VisitGnuArrayDesignator(ctx *GnuArrayDesignatorContext) interface{}

	// Visit a parse tree produced by CParser#gnuIdentifier.
	VisitGnuIdentifier(ctx *GnuIdentifierContext) interface{}

	// Visit a parse tree produced by CParser#asmArgument.
	VisitAsmArgument(ctx *AsmArgumentContext) interface{}

	// Visit a parse tree produced by CParser#asmClobbers.
	VisitAsmClobbers(ctx *AsmClobbersContext) interface{}

	// Visit a parse tree produced by CParser#asmDefinition.
	VisitAsmDefinition(ctx *AsmDefinitionContext) interface{}

	// Visit a parse tree produced by CParser#asm_.
	VisitAsm_(ctx *Asm_Context) interface{}

	// Visit a parse tree produced by CParser#toplevelAsmArgument.
	VisitToplevelAsmArgument(ctx *ToplevelAsmArgumentContext) interface{}

	// Visit a parse tree produced by CParser#asmOperand.
	VisitAsmOperand(ctx *AsmOperandContext) interface{}

	// Visit a parse tree produced by CParser#asmOperands.
	VisitAsmOperands(ctx *AsmOperandsContext) interface{}

	// Visit a parse tree produced by CParser#asmQualifier.
	VisitAsmQualifier(ctx *AsmQualifierContext) interface{}

	// Visit a parse tree produced by CParser#volatile_.
	VisitVolatile_(ctx *Volatile_Context) interface{}

	// Visit a parse tree produced by CParser#asmQualifierList.
	VisitAsmQualifierList(ctx *AsmQualifierListContext) interface{}

	// Visit a parse tree produced by CParser#asmStatement.
	VisitAsmStatement(ctx *AsmStatementContext) interface{}

	// Visit a parse tree produced by CParser#asmStringLiteral.
	VisitAsmStringLiteral(ctx *AsmStringLiteralContext) interface{}

	// Visit a parse tree produced by CParser#gccDeclaratorExtension.
	VisitGccDeclaratorExtension(ctx *GccDeclaratorExtensionContext) interface{}

	// Visit a parse tree produced by CParser#gnuAttribute.
	VisitGnuAttribute(ctx *GnuAttributeContext) interface{}

	// Visit a parse tree produced by CParser#gnuAttributeList.
	VisitGnuAttributeList(ctx *GnuAttributeListContext) interface{}

	// Visit a parse tree produced by CParser#gnuAttributes.
	VisitGnuAttributes(ctx *GnuAttributesContext) interface{}

	// Visit a parse tree produced by CParser#gnuSingleAttribute.
	VisitGnuSingleAttribute(ctx *GnuSingleAttributeContext) interface{}

	// Visit a parse tree produced by CParser#simpleAsmExpr.
	VisitSimpleAsmExpr(ctx *SimpleAsmExprContext) interface{}

	// Visit a parse tree produced by CParser#vcSpecificModifer.
	VisitVcSpecificModifer(ctx *VcSpecificModiferContext) interface{}
}
