---
title: 概要
---

- ドメイン $D$ 上の述語 $P(x)$ は、$D$ (@def:predicate) の各オブジェクト $a$ に対してステートメント $P(a)$ を与えます。その真理セットは、$P(a)$ が true のオブジェクト $a$ で構成されており、ドメインに依存します。
- ステートメント $\forall x \, P(x)$ は、ドメイン内の各 $a$ について $P(a)$ が true である場合に true であり、少なくとも 1 つの $a$ (@def:universal-quantifier、@def:existential-quantifier) について $P(a)$ が true である場合、$\exists x \, P(x)$ は true です。有限ドメインでは、それらは長い「and」と長い「or」になります。
- 量化子はその文字をバインドし、バインドされた文字には別の名前を付けることができます。条件は、$\forall$ の後に暗黙に入り、$\exists$ の後に「and」に入ります。
- $\exists x \, P(x)$ を証明するには、証人を出してください。 $\forall x \, P(x)$ を証明するには、任意のオブジェクトを取り出し、それに対して $P$ を証明します。 1 つの反例は $\forall x \, P(x)$ を反証します。
- スワップ ルール: $\neg \forall x \, P(x)$ は $\exists x \, \neg P(x)$ を意味し、$\neg \exists x \, P(x)$ は $\forall x \, \neg P(x)$ (@prop:negate-forall、@prop:negate-exists) を意味します。量化子の条件はそのまま残ります。
- ネストされた量化子では、$\forall$ と $\exists$ の順序が重要です。 $\exists y \, \forall x \, P(x, y)$ は $\forall x \, \exists y \, P(x, y)$ を意味し、その逆は失敗します (@prop:exists-forall-implies-forall-exists)。
- ネストされたステートメントはゲームです。疑い者は $\forall$ で選択し、証明者は $\exists$ で選択し、証明者が勝利ルールを持っている場合、ステートメントは true になります。限界の定義は、3 つの手を持つゲームのようなものです。
- $\exists! \, x \, P(x)$ は、ちょうど 1 つのオブジェクトに $P$ (@def:unique-existence) があることを示します。その証明には、存在と独自性という 2 つの部分があります。
- Leanでは、`∀`の証明は関数であり、`∃`の証明は証人と証明のペアであり、`push Not`はスワップルールを適用します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\forall x \, P(x)$ |すべての $x$、$P(x)$ | |
| $\exists x \, P(x)$ | $P(x)$ を持つ $x$ が存在します | |
| $\exists! \, x \, P(x)$ | $P(x)$ を持つ $x$ は 1 つだけ存在します。 |
| `∀ ∃ ∃!` | Lean | の量化子@sec:quantifiers-in-lean |
