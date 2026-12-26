---
title: 完全性定理
---

これで、最大一貫性のあるヘンキン理論 $T^{*}$ とその項モデルが得られました。最後のステップでは、モデルという用語が $T^{*}$ の文を正確に真にすることを示します。次に、その前の 3 つのステップで定理が得られます。

## 真実の補題

::: theorem thm:henk-truth-lemma (真理補題)
$T^{*}$ を、少なくとも 1 つの定数シンボルを持つ言語 $\mathcal{L}'$ における最大一貫性のあるヘンキン理論とし、$\mathfrak{A} = \mathfrak{A}_{T^{*}}$ をその項モデルとする。 $\mathcal{L}'$ の各文 $\sigma$ について、
$$ \mathfrak{A} \models \sigma \quad \text{if and only if} \quad \sigma \in T^{*} . $$
:::

::: proof
$\sigma$ の接続詞と数量詞の数 $k$ に対する帰納法により。 $k$ 未満の文をすべてクレームとみなし、@prop:henk-maximal-properties の部分を使用します。数量詞の場合は $\varphi[t/x]$ という文を使用するため、帰納法は $k$ にあり、$\sigma$ の形成にはありません。これらは $\sigma$ の一部ではありませんが、$\exists x \, \varphi$ および $\forall x \, \varphi$ よりも接続詞と数量詞が少なくなります。

1. アトミックな文章。 $\mathfrak{A} \not\models \bot$、およびパート 2 による $\bot \notin T^{*}$。$\sigma$ を $t = u$ または $R(t_1, \dots, t_n)$ とします。 @prop:henk-well-defined のパート 3 では、$T^{*} \vdash \sigma$ の場合にのみ $\mathfrak{A} \models \sigma$ が適用され、パート 1 では、$\sigma \in T^{*}$ の場合にのみこれが当てはまります。
2. $\neg \sigma$。 $\mathfrak{A} \models \neg \sigma$ は $\mathfrak{A} \not\models \sigma$ の場合のみ、$\sigma \notin T^{*}$ の場合のみ、$\neg \sigma \in T^{*}$ の場合のみ、パート 3 による。
3. $\sigma \wedge \tau$、$\sigma \vee \tau$、$\sigma \to \tau$。 @lem:psc-truth-lemma と同様に、パート 4、5、6 と 3 つの接続詞の充足節による。文 $\sigma \leftrightarrow \tau$ と文 $(\sigma \to \tau) \wedge (\tau \to \sigma)$ は、第 3 章の規則に従って互いに導出され、同じ真理値を持ちます。したがって、パート 1 では、$\leftrightarrow$ のケースが $\wedge$ および $\to$ のケースに続きます。
4. $\exists x \, \varphi$。 $\mathfrak{A}$ の各要素は、@prop:henk-well-defined のパート 2 による、クローズドターム $t$ のクラス $[t] = t^{\mathfrak{A}}$ です。閉じた項は $x$ に代入可能であるため、置換補題 (@thm:fol-substitution) により、$x$ の値が $[t]$ であるときに $\varphi$ が $\mathfrak{A}$ に当てはまる場合に限り、$\mathfrak{A} \models \varphi[t/x]$ になります。したがって、クローズドターム $t$ の $\mathfrak{A} \models \varphi[t/x]$ の場合に限り、$\mathfrak{A} \models \exists x \, \varphi$ となります。帰納法の仮説によれば、これは、ある閉じた項 $t$ に対して $\varphi[t/x] \in T^{*}$ の場合にのみ成立し、パート 7 では、$\exists x \, \varphi \in T^{*}$ の場合にのみ成立します。
5. $\forall x \, \varphi$。同様に、各クローズドターム $t$ について $\mathfrak{A} \models \varphi[t/x]$ の場合に限り $\mathfrak{A} \models \forall x \, \varphi$、各クローズドターム $t$ について $\varphi[t/x] \in T^{*}$ の場合に限り、パート 8 により、$\forall x \, \varphi \in T^{*}$ の場合に限ります。
:::

@fig:henk-truth-lemma が示すように、$\exists$ の事件では証人が仕事をします。それらがないとパート 7 は失敗し、理論には $\exists x \, \varphi$ が含まれる可能性がありますが、用語モデルの要素は $\varphi$ を満たすことができません。 $\forall$ の場合は、項モデルの各要素が閉じた項によって名前が付けられているという事実を利用しています。クローズドターム名のない要素を含む構造では、各 $\varphi[t/x]$ が true および $\forall x \, \varphi$ が false になる可能性があります。

::: figure fig:henk-truth-lemma {fig=f2-henk-truth-lemma width=0.9}
真実の補題における $\exists x \, \varphi$ の場合、左から右へ。 $\exists x \, \varphi$ という文は $T^{*}$ 内にあります。その証明公理は $\varphi[c/x] \in T^{*}$ を与えます。帰納法の仮説により、$\mathfrak{A} \models \varphi[c/x]$ が得られます。置換補題により、要素 $[c]$ は $\varphi$ を満たすため、$\mathfrak{A} \models \exists x \, \varphi$ が得られます。右から左へ戻る方法では、証人公理の代わりに ${\exists}\mathrm{I}$ を使用します。
:::

## 定理

::: theorem thm:henk-model-existence (モデルの存在)
$\mathcal{L}$ を可算言語とします。 $\mathcal{L}$ の一貫した理論にはそれぞれモデルがあります。
:::

::: proof
$T$ を一貫性のあるものにします。 $\mathcal{L}^{+}$ の最大一貫性ヘンキン理論 $T^{*}$ の場合は、@thm:henk-lindenbaum、$T \subseteq T^{*}$。言語 $\mathcal{L}^{+}$ には、$\exists x \, (x = x)$ の証人など、一定の記号があります。 $\mathfrak{A}$を$T^{*}$の項モデルとする。各 $\sigma \in T^{*}$、特に各 $\sigma \in T$ の @thm:henk-truth-lemma、$\mathfrak{A} \models \sigma$。 $\mathfrak{A}$ 構造は $\mathcal{L}^{+}$ 用の構造です。 $\mathfrak{A}_0$ を $\mathcal{L}$ に減らすと、証人 (@sec:fol-structures) が忘れられます。 $\mathcal{L}$ の式の充足条項は、$\mathcal{L}$ の記号のみを使用するため、式の帰納法により、$\mathfrak{A}_0$ と $\mathfrak{A}$ は、それぞれの割り当てで同じ $\mathcal{L}$ の式を満たします。つまり、$\mathfrak{A}_0$は$T$のモデルになります。
:::

これは **モデル存在定理** です。つまり、一貫した理論にはモデルが存在します。 @sec:henk-statement の形式 (B) であり、そこに示されているように形式 (A) が続きます。

::: theorem thm:henk-completeness (ゲーデルの完全性定理)
$\mathcal{L}$ を可算言語、$T$ を $\mathcal{L}$ の理論、$\varphi$ を $\mathcal{L}$ の公式とします。 $T \models \varphi$の場合は$T \vdash \varphi$。
:::

::: proof
$\varphi$ という文の場合、$T \nvdash \varphi$ とします。次に、$T \cup \{\neg \varphi\}$ は一貫しており、@thm:henk-model-existence によってモデル $\mathfrak{B}$ になります。次に、$\mathfrak{B} \models T$ と $\mathfrak{B} \not\models \varphi$、つまり $T \not\models \varphi$ です。自由変数を含む式の場合は、@sec:henk-statement のようにユニバーサル クロージャを使用します。
:::

これは **ゲーデルの完全性定理** です。健全性により、次の結果、@cor:psc-strong-completeness の一次形式が得られます。

::: corollary cor:henk-strong-completeness (健全性と完全性)
$\mathcal{L}$ を可算とします。各理論 $T$ と、$T \models \varphi$ の場合に限り、$\mathcal{L}$、$T \vdash \varphi$ の各式 $\varphi$。理論が一貫しているのは、モデルがある場合に限ります。特に、$\varphi$ が有効な場合に限り、$\vdash \varphi$。
:::

::: proof
最初のクレームは @thm:fnd-soundness と @thm:henk-completeness です。 2 番目は @cor:fnd-consistent-if-model と @thm:henk-model-existence です。最後のクレームは $T = \varnothing$ のケースです。
:::

関係 $T \models \varphi$ は、あらゆるサイズのすべての構造について語っており、それらすべてを確認する方法はありません。関係 $T \vdash \varphi$ は、シンボルの有限ツリーについて説明します。当然のことながら、この 2 つの関係は同じであると言えます。したがって、結果に関する各事実には、第 6 章のチェッカーなどのプログラムによって書き留めてチェックできる証拠があります。

## モデルのサイズ

証明は単なるモデル以上のものを提供します。これはシンボルから構築されたモデルを提供し、シンボルの数によってそのサイズが制限されます。

::: corollary cor:henk-countable-model (可算モデル)
$\mathcal{L}$ を可算とします。 $\mathcal{L}$ の各一貫した理論には、宇宙が可算であるモデルがあります。
:::

::: proof
@thm:henk-model-existence の証明におけるモデル $\mathfrak{A}_0$ のユニバースは、$\mathcal{L}^{+}$ の閉項の集合の商です。閉項は $\mathcal{L}^{+}$ の記号の文字列であるため、@lem:henk-formulas-countable の証明により可算集合を形成します。地図 $t \mapsto [t]$ は宇宙上にあるので、宇宙は @cor:card-image-countable で数えられます。
:::

その結果、驚くべき結果がもたらされます。 $\mathfrak{R}$ を言語 $\{0, 1, +, \cdot, <\}$ における順序付きの実数フィールドとし、$T$ を $\mathfrak{R}$ で真となるすべての文のセットとします。この場合、$T$ はモデルを持ち、可算宇宙を持つモデルを持っているため、一貫性があります。そのモデルは、$\mathbb{R}$ が満たす各 1 次文を満たしますが、数えられない $\mathbb{R}$ ではありません (F1、第 10 章)。したがって、$\mathbb{R}$ で真となる 1 階文は、同型までの $\mathbb{R}$ を決定しません。別のサイズの構造は、それらのすべてを満たします。第 8 章では、これをレーヴェンハイムとスコレムの定理として展開します。

モデルは有限である場合もあります。 $T = \{\forall x \, \forall y \, (x = y)\}$ の場合、各モデルには 1 つの要素があり、用語モデルには 1 つのクラスがあります。無限モデルのみを含む理論の場合、必然的に可算無限モデルが得られます。

::: check chk:henk-completeness
1. @thm:henk-truth-lemma の証明では、$\forall x \, \varphi$ の場合は @prop:henk-maximal-properties のパート 8 を使用します。パート 8 は証明にどの部分を使用しますか?
2. $T$ が定数記号のない可算言語で一貫しているようにします。 @thm:henk-model-existence の証明はどこでクローズド条件になりますか?
3. 可算言語の文 $\sigma$ は、それぞれの可算構造において真です。 @cor:henk-countable-model を使用して、$\sigma$ が有効であることを示します。
:::
