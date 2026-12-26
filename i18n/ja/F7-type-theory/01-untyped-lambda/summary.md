---
title: 概要
---

- Church の $\lambda x.M$ は、$x$ で値 $M$ を持つ関数で、$F A$ は、$F$ を $A$ (@sec:ulc-rules) に適用します。複数の引数の関数は、値が関数である 1 つの引数の関数です。純粋な微積分は変数、アプリケーションと $\lambda$ のみを保持し、その 1 つの計算ルール β は、バインドされた変数の引数を置きます。
- Pure λ-terms are trees built from variables by application and abstraction (@def:ulc-term, @fig:ulc-tree). $\operatorname{FV}(M)$ is the set of the free variables of $M$ (@def:ulc-free-variables). Terms that differ only in the names of their bound variables are α-equivalent, and are treated as equal (@def:ulc-alpha, @prop:ulc-alpha).
- 置換 $M[x := N]$ は、$x$ の自由なオカレンスを $N$ に置き換え、$N$ の自由変数 (@def:ulc-substitution、@fig:ulc-capture) をキャプチャする $\lambda$ の名前を変更します。 Two substitutions can be exchanged by the substitution lemma when $x \notin \operatorname{FV}(L)$ (@thm:ulc-substitution-lemma).
- With de Bruijn indices a bound variable is the number of $\lambda$ nodes between it and its binder (@def:ulc-de-bruijn, @fig:ulc-de-bruijn). The shift and the substitution on indices need no renaming (@def:ulc-shift, @alg:ulc-subst, @prop:ulc-shift). Two terms are α-equivalent exactly when their translations are equal, and substitution commutes with the translation (@alg:ulc-parse, @thm:ulc-de-bruijn). Lean's kernel stores bound variables in this way.
- β-reduction contracts $(\lambda x.M) N$ to $M[x := N]$ anywhere in a term, and η-reduction contracts $\lambda x.M x$ to $M$ when $x \notin \operatorname{FV}(M)$ (@def:ulc-beta-eta). A term is weakly normalizing if it has a normal form and strongly normalizing if it has no infinite reduction (@def:ulc-normalizing). $\Omega$ has no normal form, and $(\lambda x.y)\,\Omega$ has a normal form and an infinite reduction (@prop:ulc-omega, @fig:ulc-omega).
- A relation is confluent when its steps in sequence have the diamond property (@def:ulc-confluent). The β-steps do not have the diamond property, even with zero steps allowed (@prop:ulc-diamond-fails, @fig:ulc-diamond). $M$ のすべての並列リダクションは、1 つの並列ステップ (@def:ulc-development、@thm:ulc-triangle、@fig:ulc-development、@fig:ulc-triangle) で完全な開発 $M^*$ に達するため、並列リダクションが可能です (@def:ulc-parallel、@lem:ulc-parallel)。 With the tiling lemma (@lem:ulc-tiling) this proves the Church-Rosser theorem (@thm:ulc-church-rosser). So a term has at most one normal form, and the calculus is consistent (@prop:ulc-unique-normal-form). ηも合流しています(@prop:ulc-eta-confluent)。
- Normal order contracts the leftmost redex, and applicative order the leftmost innermost one (@alg:ulc-reduce, @fig:ulc-strategies).正規順序は、関数が削除する引数に対して永久に実行できる一方で、適用順序は関数が存在する場合は必ず正規形式 (@thm:ulc-normalization) になります。 Lean's `whnf` stops at weak head normal form, and `#reduce` goes on to the normal form.
- The untyped calculus computes every computable function, with Church numerals and the fixed point combinator $Y$.そのため、一部の項には正規形がなく、1932 年のチャーチのシステムのように、微積分に基づいて構築されたロジックは一貫性がありません (この章の最後にあるリンクのセクションを参照)。第 2 章以降、タイプは治療法です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\operatorname{FV}(M)$ | λ項の自由変数のセット | @sec:ulc-terms |
| $M[x := N]$ | the term $M$ with $N$ put for the free occurrences of $x$, renaming bound variables to avoid capture | |
| $\ulcorner M \urcorner$ | the translation of a named term to de Bruijn indices | @sec:ulc-de-bruijn |
| $\mathrm{shift}^d_c(M)$ | the term with $d$ added to each index of $M$ that is at least $c$ | |
| $M \to_\beta N$ | β還元の一歩 | @sec:ulc-beta-eta |
| $M \twoheadrightarrow_\beta N$ |ゼロ以上のステップでの β 還元 | @sec:ulc-beta-eta |
| $M \to_\eta N$ | η リダクションの 1 ステップ | @sec:ulc-beta-eta |
| $M \twoheadrightarrow_\eta N$ | 0 ステップ以上の η リダクション | @sec:ulc-beta-eta |
| $M \twoheadrightarrow_{\beta\eta} N$ |ゼロ以上のステップでの βη 削減 | @sec:ulc-beta-eta |
| $\mathrm{SN}$ |強力に正規化する項のセット | @sec:ulc-beta-eta |
| $\nu(M)$ | the length of the longest reduction of a strongly normalizing term | @sec:ulc-beta-eta |
| $M \Rightarrow N$ | parallel reduction, any set of redexes contracted at once | @sec:ulc-confluence |
| $M^*$ | the complete development of $M$, with every redex of $M$ contracted | |
