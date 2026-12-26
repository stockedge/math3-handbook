---
title: 概要
---

- 自己適用により、型なし計算はロジックに適さなくなります (@sec:stlc-why)。単純なタイプではそれが除外されます。
- 単純型は、$\to$ (@def:stlc-type) によってアトムから構築されます。ルール var、${\to}\mathrm{I}$ および ${\to}\mathrm{E}$ は、チャーチまたはカリー (@fig:stlc-church-curry) のスタイルで、判定 $\Gamma \vdash M : A$ (@def:stlc-context、@def:stlc-typing、@fig:stlc-rules) を導き出し、`Check` は導出 (@alg:stlc-check) を構築します。
- タイピングには弱体化、生成、そしてチャーチ流のユニークなタイプ (@prop:stlc-weakening、@prop:stlc-generation、@prop:stlc-unique-type) があります。 $x x$ (@prop:stlc-no-omega) を含む入力可能な用語はありません。 β ステップはタイプを維持します (@prop:stlc-substitution、@thm:stlc-subject-reduction)。 β 展開は必要ありません。
- 純粋項の型は、その型方程式 (@prop:stlc-equations) の解です。ロビンソンの統合はそれらを解決するか、発生チェックで失敗する (@alg:stlc-infer、@prop:stlc-unification、@fig:stlc-unification) ため、すべての型付け可能な用語には主型 (@def:stlc-unifier、@thm:stlc-principal) があります。
- ステップは、より小さい程度の冗長性 (@def:stlc-degree、@lem:stlc-created) のみを作成するため、入力されたすべての用語は、おそらくステップの指数関数の塔 (@eq:stlc-tower-lower、@fig:stlc-tower) の後に、通常の形式 (@thm:stlc-weak-normalization、@alg:stlc-normalize、@fig:stlc-degrees) になります。
- Tait の還元可能な項は CR1 から CR3 (@def:stlc-reducible、@fig:stlc-reducibility、@prop:stlc-reducible-sn) を満たし、@lem:stlc-abstraction ではすべての型付き項が還元可能 (@thm:stlc-tait) なので、強力に正規化されます (@thm:stlc-strong-normalization)。
- $N$ では、閉じた正規項は数字と $\lambda f.f$ (@lem:stlc-closed-normal) です。定義可能な関数は拡張多項式 (@fig:stlc-numerals、@thm:stlc-schwichtenberg) であるため、先行関数は (@prop:stlc-no-predecessor) ではなく、微積分は $N$ (@prop:stlc-no-interpreter) でそれ自体を解釈できません。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $o$、$o'$ |基本タイプ | |
| $A \to B$ | $A$ から $B$ までの関数の種類 | |
| $\Gamma \vdash M : A$ | $M$ という用語は、コンテキスト $\Gamma$ | ではタイプ $A$ を持ちます。 |
| $\operatorname{dom}(\Gamma)$ |コンテキスト $\Gamma$ の変数 | |
| $\lvert M \rvert$ |教会スタイルの用語、その純粋な用語の消去 | @sec:stlc-rules |
| $A \times B$、$A + B$ | 2 つのタイプの積と和 | |
| $\tau(M)$、$E(M)$ |変数を含む型と純粋項の方程式 | |
| $\delta(A)$ |タイプの次数、その高さ | @sec:stlc-weak |
| $N_A$ | $A$ の数字のタイプ $(A \to A) \to A \to A$。 $N$ は $N_o$ | @sec:stlc-weak |
| $2 \uparrow\uparrow k$ | $k$ 2 つの塔 | |
| $\mathrm{Red}_A$ | $A$ 型の約数項 | |
| $M[\vec{x} := \vec{N}]$ |同時置換 | @sec:stlc-tait |
| $\overline{n}_A$ |タイプ $A$ の教会番号 $n$ | |
