---
title: 演習
---

::: exercise exr:henk-closed-terms {level=1}
各言語で最大 $2$ の深さの閉項をカウントし、最大 $1$ の深さの閉項をリストします。

1. 定数シンボル $c$ と単項関数シンボル $f$ を含む $\{c, f\}$。
2. 2 つの定数シンボルとバイナリ関数シンボル $g$ を含む $\{a, b, g\}$。
3. 単項関数シンボルと単項関係シンボルを含む $\{f, P\}$。 $\mathcal{L}_1$ ステージにおける $\exists x \, P(x)$ の証人は何ですか?また、$\mathcal{L}_1$ にはどのクローズド条件がありますか?
:::

::: exercise exr:henk-two-constants {level=1}
定数シンボル $a$ および $b$ と単項関数シンボル $f$ を持つ $\mathcal{L}' = \{a, b, f\}$ とし、$T = \{f(a) = b\}$ とします。 $\sim_T$のクラスと関数$f^{\mathfrak{A}_T}$について説明します。 $\mathfrak{A}_T$は$T$のモデルですか? $T$ のモデルと健全性を使用して、$T \nvdash a = b$ を示します。
:::

::: exercise exr:henk-two-derivations {level=1}
第 3 章のルールの $\neg (\alpha \to \beta) \vdash \alpha$ と $\neg (\alpha \to \beta), \beta \vdash \bot$ の導出を与えてください。どちらが RAA を使用しますか?
:::

::: exercise exr:henk-not-model {level=1}
言語 $\{c, P\}$ で、$T = \{\exists x \, P(x), \neg P(c)\}$ の用語モデルを検索します。 $T$のモデルではないことを示します。 @sec:henk-statement の計画のどのステップがスキップされましたか?
:::

::: exercise exr:henk-witness-tree {level=2}
$\varphi = P(x)$と$\chi = \forall y \, \neg (\exists x \, P(x) \to P(y))$の@lem:henk-one-witnessの証明における$\chi \vdash \bot$の導出をツリーとして書き出します。 ${\exists}\mathrm{E}$のステップにマークを付けて状態を確認します。
:::

::: exercise exr:henk-numerals {level=2}
$\mathcal{L}' = \{0, S\}$ を定数記号 $0$ と単項関数記号 $S$ とします。空理論の項モデルが $(\mathbb{N}, 0, n \mapsto n + 1)$ と同型であることを示します。次に、$\mathbb{N}$ では真で、理論 $\{S(S(0)) = 0\}$ の項モデルでは偽である $\mathcal{L}'$ の文を見つけます。
:::

::: exercise exr:henk-witness-semantic {level=2}
$\mathfrak{B}$ を $\mathcal{L}$ における理論 $T$ のモデルとする。 $\mathfrak{B}$ が、$T \cup W$ のモデルである $\mathcal{L}^{+}$ の構造 $\mathfrak{B}^{+}$ に拡張できることを示します。証人の解釈を段階的に定義します。証拠はどこで選択を行うのでしょうか?モデルがまだわかっていない理論に対して、この議論は @thm:henk-witness-conservative を証明できないのはなぜですか?
:::

::: exercise exr:henk-no-witness {level=2}
言語 $\{c, P\}$ では、$\mathfrak{B}$ に $c^{\mathfrak{B}} = 0$ と $P^{\mathfrak{B}} = \{1\}$ を含むユニバース $\{0, 1\}$ があり、$T^{*}$ が $\mathfrak{B}$ の真の文のセットであるとします。 $T^{*}$ が最大一貫理論であること、各閉じた項 $t$ について $\exists x \, P(x) \in T^{*}$ および $P(t) \notin T^{*}$ であることを示します。つまり、$T^{*}$はヘンキン理論ではありません。
:::

::: exercise exr:henk-equational {level=2}
$E$ を、少なくとも 1 つの定数記号を持ち、関係記号を持たない言語の一連の閉じた方程式であるとします。項モデル $\mathfrak{A}_E$ が $E$ のモデルであることを示します。完全性定理を使わずに、$E \models t = u$ は閉じた項 $t$ および $u$ に対して $E \vdash t = u$ を意味すると結論付けます。閉じた方程式の代わりに文 $\forall x \, (f(x) = x)$ に対してこの議論が失敗するのはなぜですか?
:::

::: exercise exr:henk-compute {level=2 compute=true}
Examples/F2/termmodel の `Closure` を使用して、深さ $5$ で $E = \{f^3(c) = c, f^5(c) = c\}$ のクラスを計算し、深さ $1$ および $3$ でバイナリ $g$ を使用して $E = \{g(a, b) = a, g(a, a) = b\}$ のクラスを計算します。最初の呼び出しが深さ $3$ で失敗するのはなぜですか?次に、$E$ と 2 つの閉じた項 $t$ および $u$ を取り、これらの項の最大の深さとして $d$ を取り、@prop:henk-closure-correct によって $E \vdash t = u$ かどうかを決定する関数を作成します。否定的な答えの場合は、`Structure` の構造を返し、examples/F2/fol の `Value` で、その構造が $t = u$ が false である $E$ のモデルであることを確認します。
:::

::: exercise exr:henk-truth-lemma-fails {level=3}
$T^{*}$を@exr:henk-no-witnessの理論とする。用語モデル $\mathfrak{A}_{T^{*}}$ について説明し、それに対して失敗する @thm:henk-truth-lemma の証明の事例を見つけてください。 $\sigma \in T^{*}$ および $\mathfrak{A}_{T^{*}} \not\models \sigma$ を含む文 $\sigma$ と、$\tau \notin T^{*}$ および $\mathfrak{A}_{T^{*}} \models \tau$ を含む文 $\tau$ を検索します。
:::

::: exercise exr:henk-compactness {level=3}
$\mathcal{L}$ を可算とします。

1. 理論の有限部分集合のそれぞれが一貫している場合、理論が一貫していることを証明します。
2. @cor:henk-strong-completeness を使用してコンパクト性定理を証明します。理論 $T$ の各有限サブセットにモデルがある場合、$T$ にもモデルがあります。
3. 理論 $T$ には、各 $n$ に対して少なくとも $n$ 要素を持つモデルがあります。 $T$ に無限モデルがあることを示します。 $\lambda_n$ または @prop:fol-at-least-n の文を使用します。
:::

::: exercise exr:henk-no-equality {level=3}
式に等号はなく、ルールは ${=}\mathrm{I}$ と ${=}\mathrm{E}$ を除いた第 6 章のルールとします。この微積分のモデル存在定理を、商のない閉じた項自体の集合である項モデルを使用して証明します。この章のどのステップが短くなりますか?要素が 1 つのモデルを持つ $\{P\}$ の理論 $\{\forall x \, \forall y \, (P(x) \leftrightarrow P(y))\}$ であっても、この項モデルの宇宙は常に無限であることを示します。なぜ等価性のない文は、構造には最大 1 つの要素しかないと言えないのでしょうか?
:::

::: exercise exr:henk-free-variables {level=3}
式のセット $\Gamma$ について、$\Gamma \models \varphi$ は、$\Gamma$ の各式を満たす各構造と代入が $\varphi$ を満たすことを意味します。可算言語の場合、$\Gamma \models \varphi$ は $\Gamma \vdash \varphi$ を意味することを証明します。 $\Gamma$ または $\varphi$ で空いている各変数 $x$ を新しい定数 $c_x$ に置き換え、@thm:henk-completeness を適用し、@cor:henk-new-constant で返します。
:::

::: exercise exr:henk-henkin {level=4 source=henkin1949}
[@henkin1949] の証明を読み、証人の構成を @def:henk-witness と比較します。次に、次の変形を証明します。新しい定数のリスト $d_0, d_1, d_2, \dots$ を $\mathcal{L}$ に追加し、より大きな言語の文のリスト $\sigma_0, \sigma_1, \dots$ を追加します。 @thm:henk-lindenbaum と同様に、$T_n$ から $T_{n + 1}$ をビルドします。また、$\sigma_n = \exists x \, \varphi$ を追加する場合、$T_n$ にも $\varphi$ にも存在しない最初の $d_k$ に $\varphi[d_k/x]$ も追加します。 $T_0$ が $\mathcal{L}$ にあるときにそのような $d_k$ が存在すること、各 $T_n$ が一貫していること、および和集合が最大一貫したヘンキン理論であることを示してください。
:::

::: exercise exr:henk-godel {level=4 source=godel1930}
[@godel1930] の証明は、prenex 形式の式で機能します。そのスタイルで次の場合を証明してください。関係記号と 1 つの定数 $c$ を持つ言語で、$\varphi$ に量化子、関数記号、等号記号がない $\sigma = \forall x \, \exists y \, \varphi(x, y)$ を置き、$t_0 = c$ と書きます。各 $n$ について、数量詞のない文 $\varphi(t_0, t_1) \wedge \varphi(t_1, t_2) \wedge \cdots \wedge \varphi(t_{n - 1}, t_n)$ が満たされるとします。ここで、$t_1, t_2, \dots$ は新しい定数です。 $\sigma$ には、第 4 章のコンパクト性定理 (@thm:psc-compactness)、命題変数として読み取られる原子文、および宇宙 $\{t_0, t_1, t_2, \dots\}$ を使用したモデルがあることを示します。一般的なケースについては論文を読んでください。
:::

::: exercise exr:henk-hintikka {level=4 source=smullyan1968}
$\mathcal{L}'$ を、少なくとも 1 つの定数記号を持ち、等価記号を持たない言語とする。 $\mathcal{L}'$ の文の集合 $H$ は、次のプロパティを持つ場合、*Hintikka 集合* です。 $\bot \notin H$ であり、その否定とともに $H$ にはアトミック文はありません。 $\neg \neg \sigma \in H$の場合は$\sigma \in H$。 $\sigma \wedge \tau \in H$の場合は$\sigma \in H$と$\tau \in H$、$\neg (\sigma \wedge \tau) \in H$の場合は$\neg \sigma \in H$または$\neg \tau \in H$。 $\sigma \vee \tau \in H$の場合は$\sigma \in H$または$\tau \in H$、$\neg (\sigma \vee \tau) \in H$の場合は$\neg \sigma \in H$および$\neg \tau \in H$。 $\sigma \to \tau \in H$ の場合は $\neg \sigma \in H$ または $\tau \in H$、$\neg (\sigma \to \tau) \in H$ の場合は $\sigma \in H$ および $\neg \tau \in H$。 $\exists x \, \varphi \in H$ の場合、クローズドターム $t$ については $\varphi[t/x] \in H$、$\neg \forall x \, \varphi \in H$ の場合、クローズドターム $t$ については $\neg \varphi[t/x] \in H$。 $\forall x \, \varphi \in H$ の場合、各終了期間 $t$ の $\varphi[t/x] \in H$、$\neg \exists x \, \varphi \in H$ の場合、各終了期間 $t$ の $\neg \varphi[t/x] \in H$。 [@smullyan1968] のように、Hintikka の補題を証明します。各 Hintikka セットには、その世界が閉じた項のセットであるモデルがあります。 @thm:henk-truth-lemma と比較してください: 最大一貫性のあるヘンキン理論のどの特性が真理補題の証明に使用されますか?また、そのうちのどれがヒンティカ集合に欠けていますか?
:::
