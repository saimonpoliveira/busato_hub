export type ScreenRuleResult = boolean | { allowed: false; message?: string };

export interface ScreenRuleEvaluation {
  allowed: boolean;
  message: string;
}

export const DEFAULT_CANNOT_CREATE_MESSAGE = 'Não é possível incluir registro.';
export const DEFAULT_CANNOT_EDIT_MESSAGE = 'Não é possível alterar registro.';

export function evaluateScreenRule(
  result: ScreenRuleResult,
  defaultMessage: string,
): ScreenRuleEvaluation {
  if (result === true) {
    return { allowed: true, message: '' };
  }

  if (result === false) {
    return { allowed: false, message: defaultMessage };
  }

  return {
    allowed: false,
    message: result.message?.trim() || defaultMessage,
  };
}
