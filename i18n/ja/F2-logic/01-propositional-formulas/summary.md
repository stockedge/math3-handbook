---
title: 概要
---

- 記号は、命題変数 $p_0, p_1, \dots$、定数 $\bot$、結合語 $\neg, \wedge, \vee, \to, \leftrightarrow$、および 2 つの括弧 (@def:plf-propositional-variable) です。式は、構築シーケンス (@def:plf-formula) の最後の文字列です。各式はアトミック、または $\neg \psi$、または $(\psi \circ \chi)$ で、短い式は $\psi$ および $\chi$ (@lem:plf-forms) です。
- 数式はオブジェクト言語の文字列です。 $\Rightarrow$、$\Leftrightarrow$、$\models$ などのそれらに関するステートメントはメタ言語にあります。
- 各式では、左括弧から右括弧を引いた数は 0 であり、$\neg$ (@lem:plf-parenthesis-count) の文字列ではない空ではない適切な初期セグメントごとに正になります。したがって、数式の適切な最初のセグメントは数式 (@cor:plf-no-prefix) ではありません。
- 独自の可読性: 式には 1 つの形式があり、その部分は一意であるため (@thm:plf-unique-readability)、各式には 1 つのフォーメーション ツリーがあります。その証拠は再帰降下リーダー @alg:plf-parse です。ポーランド語表記は、括弧を使用しないと独特に読みやすくなります。
- 数式の帰納法は、原子の場合からすべての数式のプロパティと接続詞ごとに 1 つのステップ (@thm:plf-induction-formulas) を証明します。式の再帰では、原子式の値と接続詞ごとに 1 つのルール (@thm:plf-recursion-formulas) によって関数が定義されます。独特の可読性により、明確に定義されています。部分式、深さ、変数はこの方法で定義されます (@def:plf-subformula)。
- 真理値の割り当て $v$ は、真理値表 (@thm:plf-valuation-extension) に続くすべての式の 1 つの関数 $\overline{v}$ に拡張されます。 $\varphi$ の値は、$\operatorname{var}(\varphi)$ (@prop:plf-coincidence) 上の $v$ にのみ依存します。 @alg:plf-eval および @alg:plf-truth-table は値とテーブルを計算します。
- $\Gamma$ は、いくつかの $v$ がその各式 (@def:plf-satisfiable) を満たす場合に満たされます。 $\Gamma$ を満たす各 $v$ が $\varphi$ (@def:plf-consequence) を満たす場合、$\Gamma \models \varphi$。 $\models \varphi$ は、$\varphi$ はトートロジーであると言っています。 $\Gamma \cup \{\neg \varphi\}$ が満足できない場合 (@prop:plf-consequence-unsat) に限り、$\Gamma \models \varphi$、$\Gamma \models \varphi \to \psi$ (@prop:plf-semantic-deduction) の場合に限り、$\Gamma \cup \{\varphi\} \models \psi$。 F1 の有効な議論は、有限の多くの前提を伴う結果です。
- 置換によって結果とトートロジー (@prop:plf-substitution) が維持されるため、文字を含む法則がすべての式に当てはまります。部分式を同等の式に置き換えると、同等の式 (@prop:plf-replacement) が得られます。
- $n$ 変数の $2^{2^n}$ 真理関数 (@prop:plf-truth-function-count) があります。 $n$ 接続詞を含む $p$ および $\wedge$ の式は、カタロニア語の数字 (@prop:plf-catalan) によってカウントされます。真理値表には $2^n \ell$ のオーダーの時間がかかり、多くの変数を含む数式には長すぎます。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\bot$ | falsum、値 0 の定数式 | @sec:plf-formulas |
| $\varphi \to \psi$ |式内の含意の接続詞 | @sec:plf-formulas |
| $\varphi \leftrightarrow \psi$ |数式内の二条件の接続詞 | @sec:plf-formulas |
| $\operatorname{Sub}(\varphi)$ |式の部分式のセット | @sec:plf-induction |
| $\operatorname{var}(\varphi)$ |式に出現する変数のセット | @sec:plf-induction |
| $\overline{v}$ |真理代入 $v$ をすべての式に拡張 | |
| $\Gamma \models \varphi$ | $\varphi$ は、$\Gamma$ の意味論的な結果です。 |
| $\models \varphi$ | $\varphi$ はトートロジーです | |
| $\theta[\psi/p]$ |式 $\theta$ の各出現する $p$ は $\psi$ に置き換えられます。 |
