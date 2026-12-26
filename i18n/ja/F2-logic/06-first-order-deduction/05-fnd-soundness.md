---
title: 健全性
---

この章のルールは真実を保つように選択されています。このセクションはそれを証明します。この証明は、真理の割り当ての代わりに構造と割り当てを使用した @thm:psc-soundness の証明に、新しいルールごとに 1 つのケースを加えたものです。 ${\forall}\mathrm{I}$ と ${\exists}\mathrm{E}$ のケースは、固有変数条件が何であるかを示しています。

::: theorem thm:fnd-soundness (一次論理の健全性)
式の各セット $\Gamma$ と、一次言語の各式 $\varphi$: $\Gamma \vdash \varphi$ の場合は、$\Gamma \models \varphi$。
:::

これは、**一階論理の健全性定理**です。関係 $\models$ は @def:fol-consequence の関係です。$\Gamma$ のすべての式を満たす各構造と各代入は、$\varphi$ を満たします。文のセット $T$ と文 $\sigma$ について、定理は $T \vdash \sigma$ が $T$ の各モデルが $\sigma$ のモデルであることを意味することを示しています。

::: proof
導出 $D$ の場合、$\mathrm{Open}(D)$ をそのオープン仮定のセットとする。導出に関する帰納法 (@lem:pnd-induction-derivations) により、各一次導出 $D$ に対する $\mathrm{Open}(D) \models \varphi$ の結論が $\varphi$ であるというより強力な主張を証明します。次に、$\Gamma \vdash \varphi$ は $\mathrm{Open}(D) \subseteq \Gamma$ で導出を行い、$\Gamma \models \varphi$ が続きます。

$\mathrm{Open}(D)$の各式を満たす構造体$\mathfrak{A}$と代入$s$を修正します。 $\varphi$ は $D$ でオープンであるため、仮定は満たされます。第 3 章のルールでは、「$v$ の下の値は $1$ である」の代わりに「$\mathfrak{A}$ と $s$ が満たされる」という @thm:psc-soundness の証明の場合が適用されます。新しいケースが続きます。

${\forall}\mathrm{E}$と${\exists}\mathrm{I}$。これらのルールは、ルールとして読み取られる @cor:fol-instance の 2 つの部分です。 ${\forall}\mathrm{E}$ の場合、帰納法仮説は $\mathfrak{A} \models \forall x \, \varphi [s]$ を与え、最初の部分は $\mathfrak{A} \models \varphi[t/x] [s]$ を与えます。 ${\exists}\mathrm{I}$ の場合も 2 番目の部分を同様に使用します。

${\forall}\mathrm{I}$。 $D$ は、$\varphi$ の派生 $D'$ からの ${\forall}\mathrm{I}$ で終わるので、$\mathrm{Open}(D) = \mathrm{Open}(D')$ とします。 $a \in A$にしましょう。固有変数条件により、$x$ はどの $\gamma \in \mathrm{Open}(D')$ でも自由ではないため、$s$ と $s(x \mid a)$ は $\operatorname{FV}(\gamma)$ に一致し、@thm:fol-coincidence は $\mathfrak{A} \models \gamma [s(x \mid a)]$ を与えます。 $s(x \mid a)$ を割り当てた $D'$ の帰納仮説は、$\mathfrak{A} \models \varphi [s(x \mid a)]$ を与えます。これは各 $a$ に当てはまりますので、$\mathfrak{A} \models \forall x \, \varphi [s]$ になります。 @fig:fnd-soundness-stepはステップを示します。

${\exists}\mathrm{E}$。 $\exists x \, \varphi$の導出$D_1$と、ステップが$\varphi$を放電する$\psi$の導出$D_2$から、$D$が${\exists}\mathrm{E}$で終わるとする。 $D_1$、$\mathfrak{A} \models \exists x \, \varphi [s]$ の帰納仮説により、一部の $a \in A$ については $\mathfrak{A} \models \varphi [s(x \mid a)]$ になります。 $D_2$の互いのオープン仮定$\gamma$は$D$でオープンであり、その中で$x$はフリーではないので、@thm:fol-coincidenceは$\mathfrak{A} \models \gamma [s(x \mid a)]$になります。 $s(x \mid a)$ を割り当てた $D_2$ の帰納仮説は、$\mathfrak{A} \models \psi [s(x \mid a)]$ を与えます。 $\psi$ では $x$ が空いていないため、@thm:fol-coincidence では $\mathfrak{A} \models \psi [s]$ が与えられます。

${=}\mathrm{I}$。 $t^{\mathfrak{A}}[s] = t^{\mathfrak{A}}[s]$、つまり$\mathfrak{A} \models t = t \, [s]$。

${=}\mathrm{E}$。帰納法仮説により、$\mathfrak{A} \models t = u \, [s]$ と $\mathfrak{A} \models \varphi[t/x] [s]$ が得られます。 $b = t^{\mathfrak{A}}[s]$ とします。これは $u^{\mathfrak{A}}[s]$ でもあります。 @thm:fol-substitution にて、2回使用、
$$ \mathfrak{A} \models \varphi[t/x] [s] \iff \mathfrak{A} \models \varphi [s(x \mid b)] \iff \mathfrak{A} \models \varphi[u/x] [s] . $$
つまり、$\mathfrak{A} \models \varphi[u/x] [s]$。
:::

::: lean thm:fnd-soundness
:::

::: figure fig:fnd-soundness-step {fig=f2-fnd-soundness-step width=0.9}
@thm:fnd-soundnessの証明における${\forall}\mathrm{I}$の場合。左: オープン仮定 $\Gamma$ を使用した $\varphi$ から $\forall x \, \varphi$ へのステップと、その下の固有変数条件。右: 割り当て $s$ は $\Gamma$ を満たします。 $x$ は $\Gamma$ では無料ではないため、$s(x \mid a)$ も同様です (偶然)。帰納仮説は、各 $a$ の $s(x \mid a)$ の下に $\varphi$ を与え、$\forall$ の節は、$s$ の下に $\forall x \, \varphi$ を与えます。
:::

固有変数を含む 2 つのケースは、@fig:fnd-faulty-forall と @ex:fnd-exists-faulty が誤った結論を与えるため、条件がなければ失敗します。 ${\forall}\mathrm{I}$ の場合、$x$ が空きの開いた仮定 $\gamma$ は、$s$ では成立する可能性がありますが、$s(x \mid a)$ では失敗し、帰納仮説は $s(x \mid a)$ について何も述べません。 ${\exists}\mathrm{E}$ の場合、$\psi$ の結論は $s(x \mid a)$ の下で 1 人の証人 $a$ に対して成り立ちますが、$\psi$ で $x$ が空いているため、これは $s$ については何も示しません。

## 派生が存在しないことの証明

健全性は、すべての派生に関する質問を 1 つの構造に関する質問に変えます。

::: corollary cor:fnd-countermodel (対抗モデル)
構造 $\mathfrak{A}$ と割り当て $s$ が $\Gamma$ の各式を満たし、$\varphi$ を満たさない場合は、$\Gamma \nvdash \varphi$ になります。特に$\nvdash \bot$。
:::

::: proof
$\Gamma \vdash \varphi$ の場合、@thm:fnd-soundness による $\Gamma \models \varphi$、および $\mathfrak{A}$ と $s$ は $\varphi$ を満たします。 $\nvdash \bot$ の場合は、任意の構造と任意の割り当てを取得します。
:::

::: lean cor:fnd-countermodel
:::

この章の例では 3 つの用途を示します。まず、$P(x) \nvdash \forall x \, P(x)$: @fig:fnd-faulty-forall と $s(x) = 0$ の構造では、仮定が成り立ち、結論は失敗します。 2番目は、$\exists x \, P(x) \wedge \exists x \, Q(x) \nvdash \exists x \, (P(x) \wedge Q(x))$、@sec:fnd-existsの$P = \{0\}$と$Q = \{1\}$による構造です。 3 番目は、@fig:fnd-exchange による $\forall y \, \exists x \, R(x, y) \nvdash \exists x \, \forall y \, R(x, y)$ です。いずれの場合も、導出の検索の失敗はヒントにすぎず、対抗モデルが証拠となります。

@thm:fnd-soundness の逆は、第 7 章の主題であるゲーデルの完全性定理です。つまり、$\Gamma \models \varphi$ であれば、$\Gamma \vdash \varphi$ です。これにより、式には導出モデルまたは対抗モデルのいずれかが含まれます。命題の場合とは異なり、どちらを決定するアルゴリズムはなく、プログラムによって導出のみを列挙することができます。

::: check chk:fnd-soundness
1. ${\exists}\mathrm{E}$ の場合、@ex:fnd-exists-faulty の導出に失敗するステップはどれですか?
2. $\exists x \, P(x) \nvdash P(x)$ を示す構造体と代入を与えてください。
3. ${=}\mathrm{E}$ の場合、なぜ $\varphi$ の $x$ を $t$ と $u$ で置き換える必要がありますか?
:::
