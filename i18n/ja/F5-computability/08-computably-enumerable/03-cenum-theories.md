---
title: 理論の定理
---

F2 は、プログラムが有効な 1 階文 (@prop:henk-listable) をリストしていることを証明しました。このセクションでは、その結果とその結果の 2 つを c.e. の言語で再説明します。セット。文は、@sec:inc-numbering のように数字でコード化されます。文のコードのセットは決定可能であり、「$d$ は、仮定 $\alpha_1, \dots, \alpha_n$ からの $\sigma$ の導出をコード化する」(@prop:inc-derivation-check) という関係も決定可能です。

::: theorem thm:cenum-theories (Theorems form a c.e. set) {lean="none: Mathlib has no numbering of formulas and no proof system for first order logic"}
$T$ を、公理セットが c.e. である有限言語の理論とする。このとき、その結果の集合 $\{ \sigma : T \models \sigma \}$ は c.e です。
:::

::: proof
$T$ に公理がない場合、その結果は有効な文となり、@prop:henk-listable はそれらをリストします。それ以外の場合、@thm:cenum-equivalent-forms により、公理は計算可能な合計 $g$ の値 $g(0), g(1), \dots$ になります。 $R(\sigma, z)$ が、$z = \pi(d, n)$ と $d$ が、オープン仮定が $g(0), \dots, g(n)$ の間にある $\sigma$ の派生をコード化するとします。そうすると$R$が決まります。完全性によって、$T \models \sigma$ は $\exists z \, R(\sigma, z)$ のとき、つまりフォーム 4 になります。
:::

リストは、証人 $z$ のサイズ、つまり導出の長さによって並べられています。 @fig:cenum-theory は、ホフスタッターの MIU システムの定理を [@hofstadter1979] のようにリストします。その 1 つの公理は $\mathrm{MI}$ であり、書き換えに関する 4 つのルールがあります。リストは有限時間内に各定理に到達します。 $\mathrm{MU}$ が欠落しているとは決して言わず、その質問には不変式が必要です。つまり、$\mathrm{I}$ の文字数が $3$ の倍数になることはありません。

::: figure fig:cenum-theory {fig=f5-cenum-theory width=1.0}
$0$ から $3$ ステップまでの最短導出の長さによる MIU システムの定理。ルールは、$x\mathrm{I} \to x\mathrm{IU}$ (1)、$\mathrm{M}x \to \mathrm{M}xx$ (2)、$\mathrm{III} \to \mathrm{U}$ (3)、$\mathrm{UU} \to$ なし (4) です。矢印には、適用されるルールの番号が付いています。次のレベルでは、$14$ の定理が追加されます。 $\mathrm{MU}$ という単語は表示されません。
:::

チャーチの定理 (@thm:rice-church) の有限言語の場合、有効な文は次のとおりです。そして決められない。したがって、これらは、c.e. であるセットの 2 番目の例です。そしてco-c.eではありません。無効な文は反モデルを持つ文であり、それをリストするプログラムはありません。

完全な理論のほうが有利です。文ごとに、文またはその否定が証明され、プログラムはどちらが先に来るかを待つことができます。

::: proposition prop:cenum-complete-decidable (Complete theories are decidable) {lean="none: Mathlib has no numbering of formulas and no proof system for first order logic"}
c.e.を備えた有限言語による完全な理論。公理のセットは決定可能です。その結果のセットは決定可能です。
:::

::: proof
$C$ を結果のセット、つまり c.e とします。 by @thm:cenum-theories。完全な理論にはモデル (@def:dfn-complete-theory) があるため、$\sigma$ と $\neg \sigma$ の両方を証明することはできません。したがって、数値が文ではない場合、または $\neg \sigma$ のコードが $C$ 内にある場合、数値は正確に $C$ の外にあります。 2 つの条件は c.e. を定義します。が設定されるため、$\overline{C}$ は c.e. @prop:cenum-union により、@thm:cenum-complement が適用されます。
:::

これは有限言語に対する F2 の @rem:dfn-complete-decidable を証明します。逆から読むと、決定不可能な完全な理論には根拠がない、と書かれています。公理のセット。自然数の理論が完成しました。したがって、どのプログラムにもそれがリストされていない (@exr:inc-th-not-listable) という事実は、それが決定不可能であるということを意味します。第 9 章では、停止問題からこれを証明します。

::: check chk:cenum-theories
1. 無効な文のセットは c.e.ですか?
2. @fig:cenum-theory のリストには、$\mathrm{MU}$ が定理ではないことが示されないのはなぜですか?
3. 完全な理論 $T$ には c.e. があります。公理のセット。入力 $\sigma$ で、ディサイダーはどの 2 つの文を待ちますか?
:::
