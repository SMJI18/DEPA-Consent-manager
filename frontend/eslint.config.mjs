import globals from "globals";
import hooks from "eslint-plugin-react-hooks";

export default [
  {
    files: ["src/App.jsx", "src/main.jsx", "src/workspace/**/*.{jsx,mjs}", "e2e/*.mjs"],
    languageOptions: {
      ecmaVersion: "latest",
      parserOptions: { ecmaFeatures: { jsx: true } },
      globals: { ...globals.browser, ...globals.node },
    },
    plugins: { "react-hooks": hooks },
    rules: {
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "error",
      "no-undef": "error",
      "no-unreachable": "error",
      "no-debugger": "error",
      eqeqeq: "error",
    },
  },
];
