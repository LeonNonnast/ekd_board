import js from '@eslint/js'
import vue from 'eslint-plugin-vue'
import ts from 'typescript-eslint'
import globals from 'globals'
export default ts.config({ ignores: ['node_modules/**', 'dist/**'] },js.configs.recommended,...ts.configs.recommended,...vue.configs['flat/recommended'],{files:['**/*.vue'],languageOptions:{parserOptions:{parser:ts.parser}}},{languageOptions:{globals:{...globals.browser,...globals.node}},rules:{'vue/multi-word-component-names':'off','vue/max-attributes-per-line':'off','vue/html-self-closing':'off','vue/singleline-html-element-content-newline':'off'}})
