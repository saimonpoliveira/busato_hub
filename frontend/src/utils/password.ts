function truncate(num: number, decimals: number) {
  const factor = 10 ** decimals;
  return Math.trunc(num * factor) / factor;
}

export function senhaCriptografada(senha: string) {
  const divisor = 1.13535352;
  let code = 0;

  for (let i = 0; i < senha.length; i++) {
    const ascii = senha.charCodeAt(i);
    const aux = truncate(ascii / divisor, 8);
    code = truncate(code + aux, 8);
  }

  return code.toString();
}

export function compararSenha(senhaDigitada: string, senhaBanco: string) {
  const senhaCripto = senhaCriptografada(senhaDigitada);
  const digitada = truncate(parseFloat(senhaCripto.replace(',', '.')), 7);
  const banco = truncate(parseFloat(String(senhaBanco).replace(',', '.')), 7);
  return digitada === banco;
}

function numPwdBD(password: string) {
  let nch = 0;
  let shift = 0;
  let value = 0;

  for (let i = 0; i < password.length; i++) {
    nch = password.charCodeAt(i);
    value = nch ** 3 * shift;
    shift = (shift + 13) % 23;
  }

  return value;
}

function clearPwdBD(password: string) {
  const chars = '[]{}(),;?*! ';
  let result = password;

  for (const c of chars) {
    result = result.split(c).join('');
  }

  return result;
}

function deCriptPwdBD(password: string, key: number) {
  const MIN = 32;
  const MAX = 126;
  const NUM_PWD = 9753;
  const RANGE = MAX - MIN + 1;

  password = password.trimEnd();

  let offset = key > 1000 ? key : numPwdBD(String(NUM_PWD));

  let ret = '';

  for (let i = 0; i < password.length; i++) {
    let ch = password.charCodeAt(i);

    if (ch === 134) ch = 32;

    if (ch >= MIN && ch <= MAX) {
      ch -= MIN;
      const temp = Math.floor((RANGE + 1) * (offset + 1.5 * (i + 1)));
      ch = (ch - temp) % RANGE;
      if (ch < 0) ch += RANGE;
    }

    ch += MIN;
    ret += String.fromCharCode(ch);
  }

  return ret;
}

export function getPasswordFromDB(password: string) {
  return clearPwdBD(deCriptPwdBD(password.trim(), 0)).trim().toLowerCase();
}
