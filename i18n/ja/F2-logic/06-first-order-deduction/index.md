---
title: 一階論理の自然演繹
---

第 3 章では接続詞の証明規則を、第 5 章では一次公式とその意味を説明しました。この章はその 2 つを結び付けます。これは、第 3 章のルールに $\forall$、$\exists$、$=$ のルールを追加し、新しいシステムが結果のみを導き出すことを証明しています。ルールは F1 のプルーフの動きをコピーします。 「すべての $x$、$P(x)$ について」を証明するには、任意の $x$ を取得して、$P(x)$ を証明します。 「$P(x)$ を持つ $x$ がある」を使用するには、「$c$ をそのような要素にする」と言って、$c$ を続けます。

::: figure fig:fnd-opening {fig=f2-fnd-opening width=0.95}
$\forall x \, (P(x) \wedge Q(x)) \to \forall x \, P(x)$ の派生 (左) と段落と同じ証明 (右)。カラーのステップ ${\forall}\mathrm{I}$ は、$P(x)$ から $\forall x \, P(x)$ を終了します。これが許可されるのは、変数 $x$ がオープン仮定 $\forall x \, (P(x) \wedge Q(x))$ 内で自由ではないためです。つまり、「$x$ は任意である」という意味です。
:::

@fig:fnd-opening は主な新しいポイントを示しています。 「任意」という単語は変数の条件 (固有変数条件) になり、チェッカーはそれをテストできます。 @sec:fnd-forall に示すように、条件がないと、ルールは誤ったステートメントを導き出します。

この章は 3 つの部分から構成されます。 @sec:fnd-forall から @sec:fnd-equality は量化子と等価性のルールを提供し、@sec:fnd-practice はそれらを F1 の法則、ドリンカー公式、群の公理に基づいて使用します。 @sec:fnd-soundness は、導出可能な各式が結果であることを証明し、@sec:fnd-theories はこれを理論とその一貫性に適用します。 @sec:fnd-checkingは第3章のチェッカーを新ルールに拡張し、@sec:fnd-leanはLeanの戦術と同じルールを示します。

## 目標

この章を終えると、次のことができるようになります。

- ルール ${\forall}\mathrm{I}$、${\forall}\mathrm{E}$、${\exists}\mathrm{I}$、${\exists}\mathrm{E}$ と等価性ルールを使用し、それらの副条件をテストします。
- 数量詞の否定法則や酒飲みの公式など、一次公式の導出を見つけます。
- 導出の帰納法によって健全性定理を証明し、反モデルを使用して式に導出がないことを示します。
- モデルを使用した理論が一貫していることを示し、文の演繹定理を述べます。
- 他のテストと同じウォークで固有変数テストを使用して、プログラムによって一次導出をチェックします。

## 前提条件

第 3 章: 推論ルール、導出、オープンおよびディスチャージされた仮定、導出における帰納法 (@def:pnd-rule、@def:pnd-derivation、@def:pnd-open-assumption、@def:pnd-derivable、@lem:pnd-induction-derivations、@alg:pnd-check) が必要です。第 4 章からは、健全性定理と無矛盾集合 (@thm:psc-soundness、@def:psc-consistent) が必要になります。第 5 章からは、公式、自由変数、満足度、結果、代入 (@def:fol-formula、@def:fol-free-occurrence、@def:fol-satisfaction、@def:fol-consequence、@def:fol-substitutable、@thm:fol-coincidence、@thm:fol-substitution) が必要になります。 F1 からは、[[universal-quantifier|universal]] および [[existential-quantifier|existential]] 量化子と、F1 の第 2 章と第 3 章の証明が必要になります。
