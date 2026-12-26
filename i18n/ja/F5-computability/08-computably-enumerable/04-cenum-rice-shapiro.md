---
title: ライス・シャピロの定理
---

ライスの定理によれば、自明でないインデックス セットを決定することはできません。一部のインデックス セットはまだ C.E. です。セット $\{ e : W_e \ne \emptyset \}$ は 1 つです。$(x, t)$ のペアを検索して、$t$ ステップで停止する $x$ での $P_e$ の実行を検索します。 $\{ e : \varphi_e(3) = 5 \}$も同様です。どちらの場合も、$\varphi_e$ の有限部分は、すでに $e$ が属することを示しています。このセクションでは、すべての c.e. が重要であることを証明します。インデックス セットはこのように機能します。

::: definition def:cenum-index-ce (有限関数、例:クラス)
*有限関数* は、有限領域を持つ部分関数 $\theta \colon \mathbb{N} \rightharpoonup \mathbb{N}$ です。部分関数 $\theta$ および $\psi$ の場合、$\theta \subseteq \psi$ は、$\theta$ のドメイン内の各 $x$ の $\psi(x) = \theta(x)$ を意味します。 1 つの引数の部分計算可能関数のクラス $\mathcal{C}$ は、そのインデックス セット $\{ e : \varphi_e \in \mathcal{C} \}$ が c.e. の場合、*c.e.* になります。
:::

::: lean def:cenum-index-ce
:::

::: theorem thm:cenum-rice-shapiro (Rice-Shapiro theorem) {lean="none: the proof is long and is left to a later pass"}
$\mathcal{C}$ を c.e とします。部分計算可能な関数のクラス。次に、計算可能な部分的な $\psi$ ごとに、
$$ \psi \in \mathcal{C} \iff \theta \in \mathcal{C} \text{ for some finite } \theta \subseteq \psi . $$
:::

**ライス-シャピロ定理**は、ライス [@rice1956] とシャピロ [@shapiro1956] にちなんで名付けられました。 @fig:cenum-rice-shapiro は、1 つの関数の左から右への方向を示します。

::: figure fig:cenum-rice-shapiro {fig=f5-cenum-rice-shapiro width=0.9}
$x = 0, \dots, 9$ の関数 $\psi(x) = (x^2 + 3) \bmod 7$、および値 $0$ を取る部分関数のクラス $\mathcal{C}$。そのインデックス セットは c.e.: 入力を検索し、出力 $0$ で実行します。 $\psi$ の最初の $0$ は $x = 2$ にあるため、領域 $\{ 0, 1, 2 \}$ を持つ有限関数 $\theta$ は、塗りつぶされて描画され、すでに $\mathcal{C}$ にあります。
:::

::: proof
$A = \{ e : \varphi_e \in \mathcal{C} \}$、つまり c.e とします。証明の各半分は、半分が失敗したと想定し、リダクション $\overline{K} \le_m A$ を構築します。 @prop:cenum-union により、@prop:cenum-k-ce に対して $\overline{K}$ が作成されます。

($\Rightarrow$) $\psi \in \mathcal{C}$ とし、$\mathcal{C}$ には有限の $\theta \subseteq \psi$ が存在しないと仮定します。 s-m-n 定理により、$x$ 上の $P_{g(e)}$ が以下を行うような合計計算可能な $g$ が存在します。 $x$ ステップに対して $e$ 上で $P_e$ を実行します。実行が停止した場合はループします。そうでない場合は、$\psi(x)$ を計算します。 $e \notin K$の場合は$\varphi_{g(e)} = \psi \in \mathcal{C}$。 $t$ ステップの後に $P_e$ が $e$ で停止した場合、$\varphi_{g(e)}$ は入力 $x < t$ では $\psi$ になり、他の場所では未定義になります。これは $\psi$ 以下の有限関数であるため、$\mathcal{C}$ にはありません。したがって、$e \in \overline{K} \iff g(e) \in A$。

($\Leftarrow$) $\theta \subseteq \psi$を$\theta \in \mathcal{C}$で有限とし、$\psi \notin \mathcal{C}$とする。 s-m-n 定理により、$x$ 上の $P_{g(e)}$ は、$x$ が $\theta$ の領域内にある場合は $\theta(x)$ を出力し、そうでない場合は、$e$ 上で $P_e$ を実行して、$\psi(x)$ を計算する、計算可能な合計 $g$ が存在します。 $e \in K$ の場合は、$\theta \subseteq \psi$ 以降、$\varphi_{g(e)} = \psi \notin \mathcal{C}$ になります。 $e \notin K$の場合は$\varphi_{g(e)} = \theta \in \mathcal{C}$。再び$e \in \overline{K} \iff g(e) \in A$。
:::

この定理は、関数全体に関する質問を有限部分に関する質問に変えます。有限の部分は c.e. を形成します。独自のセット (@exr:cenum-finite-codes)。最初の用途は否定的です。

::: proposition prop:cenum-tot (全体性、空虚、そして有限性)
$\mathrm{Tot} = \{ e : \varphi_e \text{ is total} \}$、$\overline{\mathrm{Tot}}$、$E = \{ e : W_e = \emptyset \}$、$\mathrm{Fin} = \{ e : W_e \text{ is finite} \}$ のセットはいずれも c.e. ではありません。
:::

::: proof
同一性は完全なものですが、有限関数は完全なものではありません。したがって、合計関数のクラスは左から右への方向を分割し、$\mathrm{Tot}$ は c.e. ではありません。他の 3 つのクラスには、すべての関数の有限部分である空の関数が含まれています。右から左の方向で、c.e.それを含むクラスには、すべての部分的な計算可能な関数が含まれます。アイデンティティは完全であり、無限の領域を持っているため、3 つのどれも当てはまりません。
:::

::: lean prop:cenum-tot
:::

したがって、$\mathrm{Tot}$ は c.e. のどちらでもありません。共同研究者でもありません。 $\mathrm{Tot} \le_m K$ を削減すると、$\mathrm{Tot}$ が c.e. になります。 (@prop:cenum-union)、1 から $\overline{K}$ にすると、co-c.e になります。どちらも存在せず、第 7 章で約束されている意味では、$\mathrm{Tot}$ は $K$ よりも困難です。@fig:cenum-landscape は、章のセットを配置します。

::: figure fig:cenum-landscape {fig=f5-cenum-landscape width=0.9}
C.E.セットと共同研究セット。これらは、$\emptyset$ や偶数などの決定可能なセットで重複します。 $K$ および $K_0$ は c.e. です。そして決定不可能であり、それらの補数は一致します。そしてC.Eではありません。 $E$ も同様で、その補数 $\{ e : W_e \ne \emptyset \}$ は c.e.です。 $\mathrm{Tot}$ と $\mathrm{Fin}$ はどちらのクラスにも属しません。
:::

::: check chk:cenum-rice-shapiro
1. セット $\{ e : 5 \in W_e \}$ は c.e.です。関数をそのクラスに入れる有限関数はどれですか?
2. $\{ e : \varphi_e \text{ is the constant } 0 \}$ が c.e. ではないのはなぜですか?
3. $\mathrm{Fin}$ は共同経営者ですか?
:::
