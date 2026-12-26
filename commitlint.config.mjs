export default {
  extends: ['@commitlint/config-conventional'],
  rules: {
    // 大文字始まりの件名を許可する
    'subject-case': [0],
  },
};
