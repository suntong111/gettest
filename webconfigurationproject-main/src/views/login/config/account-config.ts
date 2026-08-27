import { passwordRules, usernameRules } from '@/utils/validator'

export const rules = {
  name: usernameRules,
  password: passwordRules
}
