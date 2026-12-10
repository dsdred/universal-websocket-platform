"use strict";
const ConfigurationName = (() => {
  function trimGoSpace(value) {
    // Go strings.TrimSpace follows Unicode White_Space, including NEL but excluding BOM.
    return value.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, "");
  }

  function validate(value, required, tooLong) {
    const name = trimGoSpace(value);
    if (!name) return { error: required };
    if ([...name].length > 100) return { error: tooLong };
    return { name };
  }

  return { trimGoSpace, validate };
})();
