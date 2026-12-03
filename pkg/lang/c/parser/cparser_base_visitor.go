// Code generated from CParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // CParser
import "github.com/antlr4-go/antlr/v4"

type BaseCParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseCParserVisitor) VisitCompilationUnit(ctx *CompilationUnitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitConstant(ctx *ConstantContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitEnumerationConstant(ctx *EnumerationConstantContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitPredefinedConstant(ctx *PredefinedConstantContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitPrimaryExpression(ctx *PrimaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitExprList(ctx *ExprListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGenericSelection(ctx *GenericSelectionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGenericAssocList(ctx *GenericAssocListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGenericAssociation(ctx *GenericAssociationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitPostfixExpression(ctx *PostfixExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitArgumentExpressionList(ctx *ArgumentExpressionListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitUnaryExpression(ctx *UnaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitCastExpression(ctx *CastExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitMultiplicativeExpression(ctx *MultiplicativeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAdditiveExpression(ctx *AdditiveExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitShiftExpression(ctx *ShiftExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitRelationalExpression(ctx *RelationalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitEqualityExpression(ctx *EqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAndExpression(ctx *AndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitExclusiveOrExpression(ctx *ExclusiveOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitInclusiveOrExpression(ctx *InclusiveOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitConditionalExpression(ctx *ConditionalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAssignmentExpression(ctx *AssignmentExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitExpression(ctx *ExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitConstantExpression(ctx *ConstantExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDeclaration(ctx *DeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDeclarationSpecifiers(ctx *DeclarationSpecifiersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDeclarationSpecifier(ctx *DeclarationSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitInitDeclaratorList(ctx *InitDeclaratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitInitDeclarator(ctx *InitDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAttributeDeclaration(ctx *AttributeDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitStorageClassSpecifier(ctx *StorageClassSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypeSpecifier(ctx *TypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitStructOrUnionSpecifier(ctx *StructOrUnionSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitStructOrUnion(ctx *StructOrUnionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitMemberDeclarationList(ctx *MemberDeclarationListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitMemberDeclaration(ctx *MemberDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitSpecifierQualifierList(ctx *SpecifierQualifierListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypeSpecifierQualifier(ctx *TypeSpecifierQualifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitMemberDeclaratorList(ctx *MemberDeclaratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitMemberDeclarator(ctx *MemberDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitEnumSpecifier(ctx *EnumSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitEnumeratorList(ctx *EnumeratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitEnumerator(ctx *EnumeratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitEnumTypeSpecifier(ctx *EnumTypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAtomicTypeSpecifier(ctx *AtomicTypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypeofSpecifier(ctx *TypeofSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypeofSpecifierArgument(ctx *TypeofSpecifierArgumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypeQualifier(ctx *TypeQualifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitFunctionSpecifier(ctx *FunctionSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAlignmentSpecifier(ctx *AlignmentSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDeclarator(ctx *DeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDirectDeclarator(ctx *DirectDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitPointer(ctx *PointerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypeQualifierList(ctx *TypeQualifierListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitParameterTypeList(ctx *ParameterTypeListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitParameterList(ctx *ParameterListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitParameterDeclaration(ctx *ParameterDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypeName(ctx *TypeNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAbstractDeclarator(ctx *AbstractDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDirectAbstractDeclarator(ctx *DirectAbstractDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTypedefName(ctx *TypedefNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitInitializer(ctx *InitializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitInitializerList(ctx *InitializerListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDesignation(ctx *DesignationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDesignatorList(ctx *DesignatorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDesignator(ctx *DesignatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitStaticAssertDeclaration(ctx *StaticAssertDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAttributeSpecifierSequence(ctx *AttributeSpecifierSequenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAttributeSpecifier(ctx *AttributeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAttributeList(ctx *AttributeListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAttribute(ctx *AttributeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAttributeToken(ctx *AttributeTokenContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAttributeArgumentClause(ctx *AttributeArgumentClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitBalancedTokenSequence(ctx *BalancedTokenSequenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitBalancedToken(ctx *BalancedTokenContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitStatement(ctx *StatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitLabeledStatement(ctx *LabeledStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitCompoundStatement(ctx *CompoundStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitBlockItemList(ctx *BlockItemListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitBlockItem(ctx *BlockItemContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitExpressionStatement(ctx *ExpressionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitSelectionStatement(ctx *SelectionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitIterationStatement(ctx *IterationStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitForCondition(ctx *ForConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitForDeclaration(ctx *ForDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitForExpression(ctx *ForExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitJumpStatement(ctx *JumpStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitTranslationUnit(ctx *TranslationUnitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitExternalDeclaration(ctx *ExternalDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitFunctionDefinition(ctx *FunctionDefinitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitDeclarationList(ctx *DeclarationListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitFunctionBody(ctx *FunctionBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitIdentifierList(ctx *IdentifierListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGnuArrayDesignator(ctx *GnuArrayDesignatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGnuIdentifier(ctx *GnuIdentifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmArgument(ctx *AsmArgumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmClobbers(ctx *AsmClobbersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmDefinition(ctx *AsmDefinitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsm_(ctx *Asm_Context) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitToplevelAsmArgument(ctx *ToplevelAsmArgumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmOperand(ctx *AsmOperandContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmOperands(ctx *AsmOperandsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmQualifier(ctx *AsmQualifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitVolatile_(ctx *Volatile_Context) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmQualifierList(ctx *AsmQualifierListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmStatement(ctx *AsmStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitAsmStringLiteral(ctx *AsmStringLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGccDeclaratorExtension(ctx *GccDeclaratorExtensionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGnuAttribute(ctx *GnuAttributeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGnuAttributeList(ctx *GnuAttributeListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGnuAttributes(ctx *GnuAttributesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitGnuSingleAttribute(ctx *GnuSingleAttributeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitSimpleAsmExpr(ctx *SimpleAsmExprContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCParserVisitor) VisitVcSpecificModifer(ctx *VcSpecificModiferContext) interface{} {
	return v.VisitChildren(ctx)
}
