---
title: 概要
---

- ペアノ システムは、$z$ が $s$ の値ではなく、帰納法理が成り立つ (@def:peano-system) ような、開始 $z$ と単射ステップ $s$ を持つセットです。それぞれの公理が必要です。いずれかの公理を削除すると、@ex:nq-not-peano のシステムが可能になります。
- 再帰定理 (@thm:recursion-theorem) は、各 $a \in X$ および各 $g \colon X \to X$ に対して、$f(0) = a$ および $f(s(n)) = g(f(n))$ を持つ $f \colon \mathbb{N} \to X$ が 1 つだけ存在することを示しています。その証明は、2 つのルールが強制法する最小のペアのセットをとり、それが関数のグラフであることを示します。
- $\mathbb{N}$ の加算と乗算は、再帰定理 $m + s(n) = s(m + n)$ および $m \cdot s(n) = mn + m$ (@eq:nq-add、@eq:nq-mul) に基づいています。可換性やキャンセルなどのルールの後に帰納法が続きます (@prop:nat-add-comm、@prop:nq-add-cancel、@prop:nq-mul-rules)。注文 $m \leq n$ ($n = m + k$ を意味します) は、$m$ と $s(m)$ (@prop:nq-nat-order) の間に数字のない合計注文です。
- 整数は、$a + d = b + c$ の下の自然数のペア $(a, b)$ のクラスです。積 $[(a, b)] \cdot [(c, d)] = [(ac + bd, ad + bc)]$ は明確に定義されており (@prop:nq-int-mul)、$\mathbb{Z}$ はゼロ除数がなく全次数を持つ可換環 (@prop:nq-int-rules) です。この定義によれば、マイナスにマイナスを掛けるとプラスになります。
- 有理数は、$ad = bc$ (@def:rat-pair) の下の $\mathbb{Z} \times \mathbb{Z}^{*}$ のペアのクラスです。分数のルールは明確に定義されており、$\mathbb{Q}$ は順序付きフィールド (@prop:rat-pair-field-ops) です。各有理数は最下位項 (@prop:nq-lowest-terms) に正確に 1 つのペアを持ち、その小数展開は鳩の穴原理 (@prop:nq-decimal-repeats) によって繰り返されます。
- 2 未満の平方を持つ有理数のセットは上で制限されます。最大要素がなく、その上限にも最小要素がないため、$\mathbb{Q}$ (@prop:rationals-gap) には最小上限がありません。マップ $N(b) = \frac{b^2 + 2}{2b}$ は、$\sqrt2$ に近い有理的な上限を示します。
- 実数は、$\mathbb{Q}$ を含む完全な順序付きフィールドを形成する必要があります。 N1 はこれを公理として採用し、Dedekind カットまたは Cauchy シーケンスのクラスによって $\mathbb{Q}$ から構築できます。チェーン $\mathbb{N} \subset \mathbb{Z} \subset \mathbb{Q} \subset \mathbb{R}$ の各ステップは、操作またはプロパティを取得し、別の操作またはプロパティを失います。
- Lean では、コンストラクター `zero` および `succ` を持つ帰納型はペアノ システム、帰納的定義はパターン マッチングによる関数、帰納法による証明は戦術 `induction` です。 Mathlib の `ℚ` は、各有理数を最低項で保存します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathbb{N}$ |自然数 0、1、2 などの集合 | @sec:peano-axioms |
| $\mathbb{Z}$ |整数のセット ...、-2、-1、0、1、2 など | @sec:integer-pairs |
| $\mathbb{Z}^{*}$ | 0 | 0 以外の整数の集合@sec:rationals |
| $\mathbb{Q}$ |有理数の体 | @sec:rationals |
