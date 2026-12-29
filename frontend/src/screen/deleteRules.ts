import { GRID_CANNOT_DELETE_MESSAGE } from '../components/grid/gridDeleteKeyboard';
import { evaluateScreenRule, type ScreenRuleEvaluation, type ScreenRuleResult } from './screenRules';

export type DeleteRuleResult = ScreenRuleResult;
export type DeleteRuleEvaluation = ScreenRuleEvaluation;

export function evaluateDeleteRule(result: DeleteRuleResult): DeleteRuleEvaluation {
  return evaluateScreenRule(result, GRID_CANNOT_DELETE_MESSAGE);
}
