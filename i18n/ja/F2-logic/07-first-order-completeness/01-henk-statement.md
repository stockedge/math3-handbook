---
title: 声明
---

このセクションでは、定理を 2 つの形式で述べ、それらの形式が同等であることを証明し、証明の計画を示します。 @sec:henk-completeness を通じて、言語 $\mathcal{L}$ は可算です。その定数、関数、および関係記号のセットは可算です。 @sec:henk-uncountable はこの状態を解消します。

## 定理の 2 つの形式

$T$ を $\mathcal{L}$ (@def:fnd-consistent-theory) の理論とし、$\sigma$ を $\mathcal{L}$ の文とします。 $T \models \sigma$ は、$T$ の各モデルが $\sigma$ (@def:fol-consequence) のモデルであることを意味し、$T \vdash \sigma$ は、$\sigma$ の 1 次微分が $T$ (@def:fnd-derivable) にすべての未解決の仮定を持つことを意味することを思い出してください。健全性 (@thm:fnd-soundness) は、$T \vdash \sigma$ が $T \models \sigma$ を意味すると述べています。この章の定理はその逆で、次の 2 つの形式のいずれかになります。

- (A) 各理論 $T$ および各文 $\sigma$: $T \models \sigma$ の場合、$T \vdash \sigma$。
- (B) それぞれの一貫した理論にはモデルがあります。

2 つの形式は同じことを言います。 (B) と仮定し、$T \models \sigma$ とします。 $T \nvdash \sigma$ の場合、@sec:fnd-theories が引き継いだ理論に対する @prop:psc-consistent-iff の事実により、$T \cup \{\neg \sigma\}$ は一貫しています。 (B) のモデルは $\mathfrak{A}$ です。次に、$\mathfrak{A} \models T$ と $\mathfrak{A} \models \neg \sigma$、対 $T \models \sigma$。つまり$T \vdash \sigma$。逆に、(A) を想定し、$T$ にはモデルがありません。そうすると、$T$の各モデルは$\bot$のモデルが無いので、$T \models \bot$になります。 (A)により、$T \vdash \bot$と$T$は矛盾します。これは(B)の対偶表現です。

フォーム (A) には、自由変数を含む式も含まれています。 $\varphi$ に自由変数 $x_1, \dots, x_n$ がある場合、公理は文であり、$\forall$ の節の範囲はすべての値に及ぶため、$T \models \forall x_1 \cdots \forall x_n \, \varphi$ のときは正確に $T \models \varphi$ になります。そして、$T \vdash \varphi$ はまさに $T \vdash \forall x_1 \cdots \forall x_n \, \varphi$、$n$ による @prop:fnd-closure の使用です。したがって、文の (A) は数式の (A) を与えます。

形式 (A) は、ゲーデルが 1930 年に述べた完全性定理で、当時の公理体系と規則体系 [@godel1930] を対象としています。 (B) の形式はモデルの存在定理であり、それを証明する形式です。健全性では、@fig:henk-two-directions が示すように、2 つの方向は $\vdash$ と $\models$ が同じ関係であると言えます。

::: figure fig:henk-two-directions {fig=f2-henk-two-directions width=0.85}
関係 $T \vdash \sigma$ (導出、有限ツリー) と $T \models \sigma$ (すべてのモデルの真理)。健全性は左から右へ（第 6 章）、完全性は右から左へ（この章）。下の行は形式 (B) とその逆です。理論はモデルがある場合に正確に一貫しています。完全性は左から右へ、健全性は右から左へ進みます。
:::

## 証明の計画

第 4 章の命題定理の証明には 3 つのステップがありました。一貫した集合は最大の一貫した集合まで拡張され、その集合内の変数から代入が読み取られ、真理補題はその代入が集合全体を真にすることを示しました。一次論理の 3 番目のステップには新たな問題があります。構造は、理論の各 $\exists$ 文に、それを真にする要素を与えなければなりません。以下の証明には @fig:henk-plan に示す 4 つのステップがあります。

::: figure fig:henk-plan {fig=f2-henk-plan width=0.95}
証明の 4 つのステップ。 $\mathcal{L}$ の一貫した理論 $T$ は、より大きな言語 $\mathcal{L}^{+}$ (@sec:henk-witnesses) の証人公理 $W$ を取得します。理論 $T \cup W$ は、最大一貫性理論 $T^{*}$ (@sec:henk-maximal) に拡張されます。 $T^{*}$ の期間モデルは、$\mathcal{L}^{+}$ (@sec:henk-term-model) のクローズド期間から構築されます。真実の補題は、この構造が $T^{*}$ のモデルであり、したがって $T$ (@sec:henk-completeness) のモデルであることを示しています。
:::

1. 証人たち。各文 $\exists x \, \varphi$ に、新しい定数 $c$ と公理 $\exists x \, \varphi \to \varphi[c/x]$ を追加します。新しい理論は依然として一貫しています。
2. 最大理論。リンデンバウムの補題の証明を使用して、より大きな言語の各文 $\sigma$ に $\sigma$ または $\neg \sigma$ を含む一貫した理論に理論を拡張します。
3. 期間モデル。宇宙を閉じた項の集合とし、理論に方程式が含まれる場合に 2 つの項が特定されるとします。それぞれのシンボルを理論に基づいて解釈します。
4. 真実の補題。文に対する帰納法によって、用語モデルが最大理論の文を正確に満たすことを証明します。証人は$\exists$の事件を証言する。

ステップ 2 と 4 は第 4 章を繰り返します。ステップ 1 と 3 は新しく、第 6 章の $\exists$ と $=$ のルールが入ります。ステップ 1 では ${\exists}\mathrm{E}$ と固有変数条件を使用し、ステップ 3 では等価規則を使用して商を適切に定義します。

証明は、与えられた結果の導出を見つける方法を教えてくれません。これは、第 4 章の証明のように、導出が存在しない場合には、対抗モデルが存在することを示しています。 @sec:henk-consequences はこの点に戻ります。定理により、導出が存在する場合に導出の検索が成功しますが、導出が存在しない場合は検索も検出できません。

::: check chk:henk-statement
1. 形式 (B) を使用して、理論 $\{\forall x \, P(x), \exists x \, \neg P(x)\}$ が矛盾しており、導出がないことを示します。
2. 理論 $T$ には 2 要素のモデルと 3 要素のモデルがあります。 $T$ から $\forall x \, \forall y \, (x = y)$ を導出できますか? $T$ はその否定を導き出すことができますか?
3. ステップ 1 をスキップした場合、1 つの定数 $c$、1 つの単項関数記号 $f$、および 1 つの単項関係記号 $P$ を含む言語の理論 $\{\exists x \, P(x)\} \cup \{\neg P(t) : t \text{ a closed term}\}$ では、計画のどのステップが失敗しますか?
:::
