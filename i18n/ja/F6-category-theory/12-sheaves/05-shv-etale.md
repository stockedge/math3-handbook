---
title: エタレスペース
---

このセクションでは、プレシーフの茎を $X$ 上の 1 つのスペースに接着します。その連続した部分が束を形成し、各束はこのように各点の近くに見える空間から底辺のように生じます。

## 点としての細菌

::: definition def:shv-etale (エターレスペース)
$F$ を $X$ のプリシーフとします。その **エタレ空間** $\operatorname{Et}(F)$ は、$x \in X$ 上のストーク $F_x$ の素結合であり、$F_x$ を $x$ に送信するマップ $\pi \colon \operatorname{Et}(F) \to X$ を持ちます。そのトポロジは、オープン セット $U$ およびセクション $s \in F(U)$ のセット $\{ [s]_x : x \in U \}$ の基礎を持っています。
:::

::: lean def:shv-etale
:::

これらのセットが基礎を形成します。細菌 $g$ が $s \in F(U)$ と $t \in F(V)$ の集合の中にある場合、その後 $g = [s]_x = [t]_x$ となるため、$s$ と $t$ は $x$ の周りの開集合 $W$ に一致します。 $s|_W$ のセットには $g$ が含まれており、両方に含まれます。各セクション $s \in F(U)$ は、$\hat{s} \colon U \to \operatorname{Et}(F)$、$x \mapsto [s]_x$、$\pi \circ \hat{s} = 1_U$ のマップを提供します。 $t \in F(V)$の集合のプリイメージは、@eq:shv-germで開いた、$s$と$t$が同じ胚を持つ点の集合であるため、連続的である。

写像 $\pi$ は連続であり、*局所同型写像*です。各ジャームには開いた近傍、つまり $s \in F(U)$ の集合があり、その $\pi$ が開集合 $U$ に全単射的に写像します。 $\pi$ も基本開集合を開集合にマッピングするため、この全単射は [[同相同相写像|同相同相]] であり、その逆は $\hat{s}$ です。

## Sheaves and local homeomorphisms

局所同型写像 $p \colon E \to X$ の場合、セクション $\Gamma(-, p)$ は @prop:shv-continuous によって束を形成します。エタレ空間は逆方向に進み、2 つの構造は層上で互いに逆になります。

::: theorem thm:shv-etale-equivalence (Sheaves are local homeomorphisms) {lean="none: Mathlib has the étalé space as a type but no topology on it, no proof that the projection is a local homeomorphism and no equivalence between sheaves and local homeomorphisms"}
$X$ をスペースとします。

1. $X$ 上のプレシーフ $F$ の場合、マップ $s \mapsto \hat{s}$ は射 $F \to \Gamma(-, \pi)$ を形成します。これは、$F$ がシーフである場合に正確に同型です。
2. ローカル同型写像 $p \colon E \to X$ の場合、$e \in E$ を $e$ を介してローカル セクションの $p(e)$ にあるジャームに送信するマップは、$X$ 上の同型写像 $E \to \operatorname{Et}(\Gamma(-, p))$ です。

したがって、$\mathsf{Sh}(X)$ は、射として $X$ 上の連続写像を持つ局所同型写像 $E \to X$ の範疇と等価です。
:::

::: proof
1 の場合、$\widehat{s|_V} = \hat{s}|_V$ なので、マップは射を束に形成します。同型写像であれば、$F$ が束になります。 $F$ を束とします。同じ細菌を持つセクションは @prop:shv-germs-equal によって等しいため、$s \mapsto \hat{s}$ は単射的です。 $\sigma \colon U \to \operatorname{Et}(F)$ を連続区間とし、$x \in U$ とします。次に、いくつかの $s \in F(V)$ に対して $\sigma(x) = [s]_x$、そして $W_x = \sigma^{-1}(\text{set of } s) \cap V$ は、$\sigma = \hat{s}$ を含む $x$ の周りのオープン セットです。これらのローカル セクションは @prop:shv-germs-equal によるオーバーラップに同意するため、$t \in F(U)$ と $\hat{t} = \sigma$ を接着します。

2 の場合、各 $e \in E$ には、$p$ が開集合 $U$ に同相写像する開近傍 $V$ があり、$(p|_V)^{-1}$ は $e$ を通るセクションです。 $e$ までの 2 つのセクションは、それらが交わる点の開セットに同意するため、ジャームは選択に依存しません。 $s(x) = e$ を含む $U$ 上のセクション $s$ は、$x$ の周りの小さなオープン セットを $V$ にマップし、そこでは $(p|_V)^{-1}$ と等しくなります。したがって、各細菌は $E$ のちょうど 1 つの点から生じます。基本的なオープン セットは、$E$ でオープンなセット $s(U)$ に対応します。 2 つの構造は関数的であり、パート 1 と 2 は等価性の自然な同型を与えます。
:::

定理の要点は、層が $X$ と同じ局所形状を持つ $X$ 上の空間 $\operatorname{Et}(F)$ であるということです。 $U$ 上のセクションは、$U$ 上の $\pi$ の連続セクションです。

## 定数および局所定数シーブ

セット $A$ の場合、一定のプレシーフ $P_A$ のストークはすべて $A$ であり、各 $x \in U$ における $a \in P_A(U)$ のジャームは $a$ です。つまり、$\operatorname{Et}(P_A) = X \times A$、基本オープン セット $U \times \{a\}$、$A$ の離散トポロジの製品トポロジです。

::: definition def:shv-constant (定数および局所定数シーブ)
$A$をセットとします。 $X$ 上の **定数層** $\underline{A}$ は、$U$ 上のセクションとして、ローカル定数関数 $U \to A$、つまり $A$ 上の離散トポロジの連続マップを持っています。各点に開いた近傍 $U$ があり、$U$ の開いた部分集合に対する $F$ の制限が定数層と同型である場合、層 $F$ は **局所定数層** です。
:::

::: lean def:shv-constant
:::

$A$ ディスクリートでは、$\underline{A} = C(-, A)$ なので、@prop:shv-continuous による束になります。 $U$ に [[top-component|components]] $U_1, \dots, U_n$ がある場合、それぞれオープンなローカル定数関数は、各コンポーネントの 1 つの値の選択と $\underline{A}(U) \cong A^n$ です。 @fig:shv-etaleは$\underline{\{0, 1\}}$のエタレ空間を$\mathbb{R}$上に描きます。

::: figure fig:shv-etale {fig=f6-shv-etale width=0.95}
$\mathbb{R}$ 上の値 $\{0, 1\}$ を持つ定数層のエタレ空間。左: エタレ スペースは $\mathbb{R}$ の 2 つのコピーで、高さ $0$ と $1$ にあるシートで、$\mathbb{R}$ に投影されています。 $U = (0, 1) \cup (2, 3)$ のセクションは 2 つの間隔のそれぞれで 1 枚のシートを選択するため、$2^2 = 4$ のセクションがあり、図はそのうちの 1 つを描画します。右: 接続されたセット $U = (0, 3)$ 上では、ジャンプが連続していないため、セクションは 1 つのシートから別のシートにジャンプできません。 So there are $2$ sections, the two sheets.
:::

::: example ex:shv-etale (3つのエタレスペース)
1. *カバー。* $p \colon \mathbb{R} \to S^1$、$p(t) = (\cos 2 \pi t, \sin 2 \pi t)$ の場合、各開弧 $A \ne S^1$ はプリイメージとして開区間の素結合を持ち、それぞれが $A$ に同相的にマッピングされます。したがって、$p$ は局所同相写像であり、@thm:shv-etale-equivalence により、そのエタレ空間は再び $\mathbb{R}$ になります。 @fig:shv-covering が示すように、そのセクションの束 $F$ には、開いた円弧 $A \ne S^1$ および $F(S^1) = \varnothing$ ごとに $F(A) \cong \mathbb{Z}$ があります。したがって、$F$ はローカルで定数ですが、$\underline{\mathbb{Z}}(S^1) = \mathbb{Z}$ 以降は定数ではありません。
2. *連続関数。* $\mathbb{R}$ 上の束 $C$ のエタレ空間は [[hausdorff-space|Hausdorff]] ではありません。 $0$ と $0$ の $\max(0, x)$ のジャームは異なりますが、それらの周囲の基本開集合の各ペアは、$0$ に近い点 $x < 0$ 上で会合します。
3. *スパン空間。* スパン空間では、値 $\{0, 1\}$ を持つ定数プレシーフ $P$ の $\operatorname{Et}(P)$ には、各点に 2 つの $6$ 点があります。 $\{a, b\}$ にわたる連続セクションは、@fig:shv-equalizer のように、$4$ ペアです。
:::

::: figure fig:shv-covering {fig=f6-shv-covering width=0.95}
らせん $p \colon \mathbb{R} \to S^1$、$t \mapsto (\cos 2 \pi t, \sin 2 \pi t)$ のセクションの束。左: 円の上のらせんと、$A$ の 3 つのリフトを備えた円の円弧 $A$。右: 円は、$[0, 2 \pi)$ の角度 $\theta$ として、点 $(1, 0)$ で切り開かれます。 $(1, 0)$ が欠落している円弧上のセクションは、関数 $s_n(\theta) = \theta / (2 \pi) + n$ と $n \in \mathbb{Z}$ です。つまり、各オープンアーク $A \ne S^1$ に対して $F(A) \cong \mathbb{Z}$ になります。セクションを一周すると、$1$ が $n$ に追加されるため、$F(S^1) = \varnothing$ になります。
:::

::: check chk:shv-etale
1. $\underline{\{0, 1\}}$ には $(0, 1) \cup (1, 2) \cup (3, 4)$ の上にセクションがいくつありますか?
2. マップ $\mathbb{R} \to \mathbb{R}$、$t \mapsto t^2$ は局所準同型ですか? $\mathbb{R} \setminus \{0\} \to \mathbb{R}$、$t \mapsto t^2$ですか？
3. すべてのプレシーフ $F$ に対して $\pi \colon \operatorname{Et}(F) \to X$ が開いているのはなぜですか?
:::
