module.exports = {
  root: true,
  ignorePatterns: ['src/views/edit/**/*'],
  env: {
    node: true,
    'vue/setup-compiler-macros': true
  },
  extends: [
    'plugin:vue/vue3-essential',
    'eslint:recommended',
    '@vue/typescript/recommended',
    'plugin:prettier/recommended'
  ],
  parserOptions: {
    ecmaVersion: 2020
  },
  rules: {
    'no-console': process.env.NODE_ENV === 'production' ? 'warn' : 'off',
    'no-debugger': process.env.NODE_ENV === 'production' ? 'warn' : 'off',
    'vue/multi-word-component-names': 'off', //去除组件命名name的检测
    '@typescript-eslint/no-explicit-any': 'off' //去除any类型的警告
  },
  overrides: [
    {
      files: ['src/plugins/**/*.vue'],
      rules: {
        'vue/no-mutating-props': 'off'
      }
    }
  ]
}
