---
title: ヘンキン証人
---

F1 の証明では、「$P(x)$ を持つ $x$ がある」というステートメントは、そのような要素に「$c$ を $P(c)$ とする」という名前を付けることによって使用されます。第 6 章のルール ${\exists}\mathrm{E}$ は、1 つの派生内のこの動きの正式な形式です。このセクションでは、理論全体について、きっぱりと移行します。各文 $\exists x \, \varphi$ は独自の新しい定数を取得します。公理によれば、定数が存在する場合、その定数は例になります。

## 証人の言語

$\mathcal{L}$ の文に定数を追加すると、新しい言語には新しい定数について言及する新しい文 $\exists x \, \varphi$ が含まれ、それらにも証人が必要になります。したがって、定数は段階的に追加され、@fig:henk-witness-chain は言語のチェーンを示します。

::: definition def:henk-witness (証人の言語と証人の公理)
$\mathcal{L}$ を言語とします。再帰によって言語 $\mathcal{L}_0 \subseteq \mathcal{L}_1 \subseteq \mathcal{L}_2 \subseteq \cdots$ を定義します。 $\mathcal{L}_0 = \mathcal{L}$にしましょう。 $\mathcal{L}_{n - 1}$ ($n \geq 1$) の文ではない、$\exists x \, \varphi$ 形式の $\mathcal{L}_n$ の文 $\sigma$ ごとに、新しい定数シンボル $c_\sigma$ を取得し、これらの定数をすべて追加した $\mathcal{L}_{n + 1}$ を $\mathcal{L}_n$ とします。 *目撃言語*は結合 $\mathcal{L}^{+} = \mathcal{L}_0 \cup \mathcal{L}_1 \cup \mathcal{L}_2 \cup \cdots$ です。 $\mathcal{L}^{+}$ の文 $\sigma = \exists x \, \varphi$ の場合、定数 $c_\sigma$ は $\sigma$ の **ヘンキン証人** であり、文は
$$ \exists x \, \varphi \to \varphi[c_\sigma/x] $$
は $\sigma$ の *証人公理* です。すべての証人公理の集合は $W$ です。
:::

$\mathcal{L}^{+}$ の各文 $\exists x \, \varphi$ は有限個の記号の文字列であるため、いくつかの $\mathcal{L}_n$ の文であり、そのような最初の $n$ は $\mathcal{L}_{n + 1}$ でそれを証明します。 $\exists x \, \varphi$ は文であるため、$\varphi$ には $x$ 以外の自由変数はなく、$\varphi[c_\sigma/x]$ は文です。各変数に定数を代入できるため、条件は必要ありません。

::: figure fig:henk-witness-chain {fig=f2-henk-witness-chain width=0.95}
1 つの単項関係記号を持つ $\mathcal{L} = \{P\}$ の言語チェーン。 $\mathcal{L}_0$ の文 $\exists x \, P(x)$、$\exists x \, \neg P(x)$、$\exists x \, (x = x)$ は、$\mathcal{L}_1$ の証人 $c_1$、$c_2$、$c_3$ を取得します。 $\mathcal{L}_1$ の文 $\exists x \, (x = c_1)$ と $\exists x \, (P(x) \wedge x \neq c_2)$ は新しい定数について言及しており、$\mathcal{L}_2$ で証人を得ています。 $\mathcal{L}^{+}$ の各文は、その定数の段階の 1 段階後に証人を取得します。
:::

証人公理は、$\varphi[c_\sigma/x]$ が真であるとは述べていません。ある要素が $\varphi$ を満たす場合、$c_\sigma$ が満たされるということです。 $\exists x \, \varphi$ が真である構造では、そのような要素の 1 つによって $c_\sigma$ を解釈でき、公理が真となります。 $\exists x \, \varphi$ が false である構造では、公理は $c_\sigma$ の各値に対して true になります。これは、次の定理の意味論的な理由を与えます。つまり、証人 (@exr:henk-witness-semantic) を適切に解釈すると、$T$ の各モデルは $T \cup W$ のモデルになります。しかし、証明したいのはモデルの存在なので、完全性定理を証明するためにモデルを使用することはできません。証明は構文的でなければなりません。

## 新しい定数は変数として機能します

仮定のどこにも出現しない定数には情報が含まれないため、変数のように動作します。次の補助定理はこれを正確にします。

::: lemma lem:henk-new-constant (新しい定数は変数として機能します)
$D$ を定数シンボル $c$ を持つ言語の一階微分とし、$y$ を $D$ には出現しない変数とします。 $D$ 内の $c$ の各出現箇所を $y$ に置き換えます。結果 $D'$ は導出であり、その結論と未解決の仮定は、$D$ の $c$ を $y$ に置き換えたものになります。
:::

::: proof
$\psi$ の場合は $c$ を $y$ に置き換えて $\psi'$ を書き込み、項 $t$ に対する同じ操作の場合は $t'$ を書き込みます。 $D$ の各式 $\psi$ には、$y$ は存在しません。 $D$ の各変数 $x$ は $y$ ではないため、$\psi$ の帰納法により $(\psi[t/x])' = \psi'[t'/x]$ になります。導出の帰納法 (@lem:pnd-induction-derivations) を使用し、$D$ の各ステップが同じルールのステップになることを確認します。第 3 章の規則には任期に関する条件はなく、解雇も変更​​されません。 $\varphi$ の $x$ を $t$ に置換できる ${\forall}\mathrm{E}$ および ${\exists}\mathrm{I}$ の場合、手順は $\varphi'$ の $t'$ と同じルールになります。 $D$ の量化子が $y$ をバインドしないため、$t'$ の新しい変数 $y$ は置換可能です。 ${=}\mathrm{E}$も同様です。 $x$ の ${\forall}\mathrm{I}$ および ${\exists}\mathrm{E}$ の場合、$\gamma'$ の自由変数は $\gamma$ の自由変数であり、$\gamma$ で $c$ が発生する場合は $y$ が追加されます。 $x \neq y$ 以降、$x$ は、$\gamma$ で空きである場合にのみ、$\gamma'$ で空きになるため、固有変数条件は引き続き保持されます。
:::

::: corollary cor:henk-new-constant (前提条件で言及されていない定数)
$\Gamma$ を一連の式、$\varphi$ を式とします。

1. $\Gamma \vdash \varphi$ の場合、定数 $c$ は $\Gamma$ に発生せず、変数 $y$ は $\varphi$ に発生せず、次に $\Gamma \vdash \varphi[y/c]$ になります。ここで、$\varphi[y/c]$ は $\varphi$ であり、各 $c$ は $y$ に置き換えられます。
2. 新しい定数シンボルを追加して、$\mathcal{L}'$ を $\mathcal{L}$ とします。 $\Gamma$ と $\varphi$ が $\mathcal{L}$ にあり、$\mathcal{L}'$ での導出により $\Gamma \vdash \varphi$ が得られる場合、$\mathcal{L}$ での導出により $\Gamma \vdash \varphi$ が得られます。
:::

::: proof
1. $D$ が $\Gamma$ から $\varphi$ を導出し、$z$ が $D$ にも $\varphi$ でも発生しない変数であるとします。 @lem:henk-new-constant により、$c$ を $z$ に置き換えた $D$ は、$c$ が含まれていないため、同じ仮定から $\varphi[z/c]$ を導き出します。これらの仮定では変数 $z$ は自由ではないため、${\forall}\mathrm{I}$ は $\forall z \, \varphi[z/c]$ を与えます。次に、${\forall}\mathrm{E}$ と項 $y$ を組み合わせると、$\varphi[z/c][y/z] = \varphi[y/c]$ が得られます。 $y$ は $\varphi$ には出現しないため、用語 $y$ は代替可能です。
2. $\mathcal{L}'$ の導出 $D$ は、有限個の新しい定数を使用します。それらを、現在の導出では発生しない変数に一度に 1 つずつ置き換えます。 @lem:henk-new-constant による各結果は導出です。未解決の仮定と結論は、$\mathcal{L}$ にあるため変わりません。最後の結果は $\mathcal{L}$ での導出です。
:::

パート 2 では、$\mathcal{L}$ の理論 $T$ は、新しい定数を備えたより大きな言語の理論として見ると、$\mathcal{L}$ と同じ文を導き出します。特に、$T$ は、$\mathcal{L}^{+}$ で一貫しているのとまったく同じように、$\mathcal{L}$ でも一貫しており、$\bot$ の派生がどの言語であるかを言う必要はありません。

## 証人は一貫性を保つ

次の補題は 1 つの証人公理を追加します。その証明は、「$\exists x \, \varphi$ が成り立つ場合、$c$ は $\varphi(c)$ となるものとする。$c$ についてはこれ以外には何も知られていないため、矛盾は生じない」という議論の形式です。

::: lemma lem:henk-one-witness (1 つの証人の公理)
$S$ を一貫した文のセットとし、$\exists x \, \varphi$ を文とし、$c$ を $S$ にも $\varphi$ にも出現しない定数記号とします。その場合、$S \cup \{\exists x \, \varphi \to \varphi[c/x]\}$ は一貫しています。
:::

::: proof
$S \cup \{\exists x \, \varphi \to \varphi[c/x]\} \vdash \bot$ だとします。 ${\to}\mathrm{I}$、$S \vdash \neg (\exists x \, \varphi \to \varphi[c/x])$ による。 $y$ を $\varphi$ には出現しない変数とする。 $c$ は $\varphi$ にないため、@cor:henk-new-constant、$S \vdash \neg (\exists x \, \varphi \to \varphi[y/x])$ のパート 1 によって。変数 $y$ は $S$ の文では自由ではないため、${\forall}\mathrm{I}$ は文に対して $S \vdash \chi$ を与えます。
$$ \chi = \forall y \, \neg (\exists x \, \varphi \to \varphi[y/x]) . $$
$\chi \vdash \bot$ と表示されるので、$S \vdash \bot$ になりますが、これは false です。第 3 章からの 2 つの短い導出により、すべての式 $\alpha$ および $\beta$ (@exr:henk-two-derivations) に対して $\neg (\alpha \to \beta) \vdash \alpha$ および $\neg (\alpha \to \beta), \beta \vdash \bot$ が得られます。 $\chi$ から、項 $y$ を含む ${\forall}\mathrm{E}$ は $\neg (\exists x \, \varphi \to \varphi[y/x])$ を与え、一次導出は $\exists x \, \varphi$ を与えます。ここで、$[\varphi]^1$ を前提として、$\exists x \, \varphi$ で ${\exists}\mathrm{E}$ を使用します。 $\chi$ から、$x$ という用語を含む ${\forall}\mathrm{E}$ は $\neg (\exists x \, \varphi \to \varphi)$ になります。 $y$ は、$\varphi$ で $x$ が空いていた場合にのみ発生するため、$x$ という用語は $y$ の代わりに使用できます。 $[\varphi]^1$ の場合、2 番目の導出により $\bot$ が得られます。ステップ ${\exists}\mathrm{E}^1$ は $\bot$ を終了します。 $x$ は $\bot$ または文 $\chi$ 内で自由ではないため、その条件は成立します。
:::

::: theorem thm:henk-witness-conservative (証人は一貫性を保つ)
$T$ を $\mathcal{L}$ の一貫した理論とする。そうすると、$T \cup W$は$\mathcal{L}^{+}$で一貫した理論になります。さらに、各文については、$\mathcal{L}$ の $\sigma$、$T \vdash \sigma$ の場合に限り、$T \cup W \vdash \sigma$ になります。
:::

::: proof
$T \cup W \vdash \bot$ の場合、$w_i \in W$ を含む有限集合 $T \cup \{w_1, \dots, w_k\}$ は $\bot$ を導出します。定数の段階が減らないように $w_i$ を列挙します。 $w_i$ が $\mathcal{L}_{n - 1}$ にはない $\mathcal{L}_n$ の文の公理である場合、その定数 $c_i$ は $\mathcal{L}_{n + 1}$ に新しく追加されます。この場合、$\mathcal{L}$ にある $T$ には $c_j$ は発生しません。一部の $m \leq n$ および $c_i \neq c_j$ では $w_i$ が $\mathcal{L}_{m + 1}$ に含まれるため、$i < j$ の $w_i$ では発生しません。また、$\mathcal{L}_n$ にある $w_j$ の式 $\varphi_j$ でも発生しません。 @lem:henk-one-witness と $j$ の帰納により、各 $T \cup \{w_1, \dots, w_j\}$ は一致します。 $j = k$ のケースは、$w_i$ の選択と矛盾します。ここで、$T$ は、@cor:henk-new-constant のパート 2 によって開始時に $\mathcal{L}^{+}$ に一貫しています。

2 番目のクレームでは、$T \vdash \sigma$ は弱体化することで $T \cup W \vdash \sigma$ を与えます。逆に、$T \cup W \vdash \sigma$ と $T \nvdash \sigma$ を想定します。すると、$T \cup \{\neg \sigma\}$ は $\mathcal{L}$ において一貫した理論であるため、$T \cup \{\neg \sigma\} \cup W$ は最初の主張によって一貫しています。しかし、それは $\sigma$ と $\neg \sigma$ を導出します。これは矛盾しています。
:::

2 番目の主張は、証人公理が $T$ に対して *保守的* であると述べています。つまり、証人公理は $T$ に新しい定数について新しいことを証明させますが、古いシンボルについては何も新しいことを証明させません。

::: check chk:henk-witnesses
1. 言語 $\{P\}$ では、$\exists x \, (x = c_{\exists x \, P(x)})$ の証人が最初に含まれるステージはどれですか? $\exists x \, \exists y \, (x \neq y)$ の証人が最初に含まれるステージはどれですか?
2. $S$ で $c$ が発生すると、@lem:henk-one-witness が失敗するのはなぜですか? $S = \{\neg P(c), \exists x \, P(x)\}$ を取得してください。
3. @lem:henk-one-witness の証明で、なぜ $\varphi$ で $y$ が発生してはならないのでしょうか?新しい変数の代わりに $y$ を使用して $\varphi = \exists y \, (x \neq y)$ を試してください。
:::
