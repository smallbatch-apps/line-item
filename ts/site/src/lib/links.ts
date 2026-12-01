// Where the site hands off to the app. The site itself does no auth.
export const APP_URL = "https://app.lineitem.work";
export const SIGN_IN = `${APP_URL}/login`;

export function signUp(plan: string, billing: string) {
  return `${SIGN_IN}?plan=${plan}&billing=${billing}`;
}
