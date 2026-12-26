---
title: 束化
---

このセクションでは、エタレ空間の連続セクションによって、各プレ束を可能な限り最良の方法で束に変換します。有限空間で結果を計算し、超高層ビルの層を与え、アーベル群の層がアーベル圏を形成することを示します。

## プレシーフの束

::: definition def:shv-sheafification (束化)
$X$ 上のプレシーフ $F$ の **シーフ化** は、射 $\eta \colon F \to F^{\#}$ を持つシーフ $F^{\#}$ であり、束 $G$ への各射 $\varphi \colon F \to G$ は、ちょうど 1 つの射 $\psi \colon F^{\#} \to G$ に対して $\psi \circ \eta$ になります。
:::

::: lean def:shv-sheafification
:::

$F$ の 2 つの層化は、あらゆる普遍的性質と同様に、$\eta$ を尊重する 1 つの同型によって同型になります。エタレの空間がそれを与えてくれます。

::: theorem thm:shv-sheafification (束化)
$F$ を $X$ 上のプリシーフとし、$F^{\#}(U)$ を $U$ 上の $\pi \colon \operatorname{Et}(F) \to X$ の連続セクションのセットとし、$\eta_U(s) = \hat{s}$ とします。次に、$(F^{\#}, \eta)$ は $F$ の束化であり、$\eta_x \colon F_x \to F^{\#}_x$ は各 $x \in X$ の全単射です。したがって、$\mathsf{Sh}(X)$ は $\mathsf{PSh}(X)$ (@def:adj-reflective) の反射サブカテゴリです。
:::

::: proof
$F^{\#}$ は @prop:shv-continuous の束です。連続セクション $\sigma$ は、@thm:shv-etale-equivalence の証明により、各点 $x$ 付近のいくつかの $\hat{s}$ と一致するため、$\eta_x$ がオンになります。 $\hat{s}$ と $\hat{t}$ が $x$ で同じ細菌を持っている場合、$[s]_x = \hat{s}(x) = \hat{t}(x) = [t]_x$ になるため、$\eta_x$ は単射的になります。

$\varphi \colon F \to G$ と $G$ を束とします。マップ $\varphi_x$ は、$X$ 上にマップ $\operatorname{Et}(F) \to \operatorname{Et}(G)$ を形成します。これは、$s$ の基本セットを $\varphi_U(s)$ の基本セットに送信するため、連続的です。これでセクションを構成すると、$F^{\#} \to G^{\#}$、$G^{\#} \cong G$ by @thm:shv-etale-equivalence になります。これは $\psi$ と $\psi \circ \eta = \varphi$ の射です。 $\psi'$ が別の場合は $\psi_x \circ \eta_x = \psi'_x \circ \eta_x$、つまり $x$ ごとに $\psi_x = \psi'_x$ になります。したがって、$\psi_U(\sigma)$ と $\psi'_U(\sigma)$ は同じ細菌を持っており、@prop:shv-germs-equal によって同等になります。 @thm:adj-universal-arrows により、$F \mapsto F^{\#}$ は包含の左随伴になります。
:::

::: lean thm:shv-sheafification
:::

特に、$F$ が束であり、プレ束とその束化が同じ茎を持つ場合、$\eta$ はまさに同型です。

## 有限空間での層化

有限空間では、$F_x = F(U_x)$。 $U$ 上の連続セクション $\sigma$ は、$U_x$ を含む、$x$ の周りの開いた集合上の一部の $\hat{s}$ に等しくなります。したがって、$y \in U_x$ の $\sigma(y) = s|_{U_y}$、および値 $g_x = \sigma(x)$ は $g_x|_{U_y} = g_y$ を満たします。逆に、このプロパティを持つファミリーは各 $U_x$ 上の $\hat{g}_x$ であるため、連続的です。したがって、
$$ F^{\#}(U) = \{ (g_x)_{x \in U} : g_x \in F(U_x), \ g_x|_{U_y} = g_y \text{ for all } x \in U, \ y \in U_x \} , \qquad \eta_U(s) = (s|_{U_x})_{x \in U} . $$ {#eq:shv-finite-sheafify}
これは、値 $F(U_x)$ を持つ @prop:shv-finite の束です。関数 `Sheafify` は、これらのファミリを一度に 1 点ずつリストし、マップ $\eta$ も返します。

::: algorithm alg:shv-sheafify (Sheafification on a finite space) {lean="none: its spec is the description of sheaves on a finite space by families on the least open sets, which has no Lean form yet"}
1. 各オープンセット $U$
2. | $X$ の $x$ 点を順に、$U$ の外側に $g_x = -1$ を設定し、$U$ の内側にある $g_x \in F(U_x)$ をそれぞれ試します
3. |適用される以前の各ポイント $y \in U$ に対して $g_x|_{U_y} = g_y$ または $g_y|_{U_x} = g_x$ が保持される場合、$g_x$ を保持します。
4. |完全なファミリーはセクション $F^{\#}(U)$ であり、$V$ への制限により、$V$ の外側のエントリが $-1$ に設定されます。
5. $\eta_U$ が $s \in F(U)$ をファミリー $(s|_{U_x})_{x \in U}$ に送信させます
:::

```go file=examples/F6/sheaf/sheaf.go region=sheafify
g := make([]int, s.N)
var walk func(x int)
walk = func(x int) {
    if x == s.N {
        where[i][key(g)] = len(sections[i])
        sections[i] = append(sections[i], append([]int(nil), g...))
        return
    }
    if u>>x&1 == 0 {
        g[x] = -1
        walk(x + 1)
        return
    }
    for t := 0; t < p.Stalk(x); t++ {
        g[x] = t
        if p.compatible(g, u, x) {
            walk(x + 1)
        }
    }
}
walk(0)
```

テストでは、$3$ ポイントの $29$ トポロジごとに 3 つのプレシーブで関数を実行します。いずれの場合も、結果は @alg:shv-check を渡し、ストークは変化せず、プリシーフがシーフの場合、$\eta$ はすべての開セットで全単射になります。

::: example ex:shv-sheafify (3つの層化)
1. *スパン空間。* 値 $\{0, 1\}$ を持つ定数プレシーフ $P$ の場合、@eq:shv-finite-sheafify は @fig:shv-sheafification のセットを与えます。唯一の変更は $\{a, b\}$ に関するもので、$2$ 定数がすべて $4$ ペアになります。
2. *離散空間。* 離散空間 $\{p, q\}$ では、値 $\{0, 1\}$ を持つ定数プレシーフ $P$ には、@prop:shv-discrete が必要とするように、$4$ 要素を持つ $P^{\#}(\{p, q\}) = \{0, 1\}^2$ があります。
3. *セクションが多すぎます。* @ex:shv-non-sheaves と $F(\{p, q\}) = \{0, 1\}$ のプレシーフ $F$ では、すべてのストークが点になります。したがって、$F^{\#}$ は各開集合上の点であり、$\eta$ はグローバル セクションでは単射的ではありません。
:::

::: figure fig:shv-sheafification {fig=f6-shv-sheafification width=0.95}
スパン空間上の一定のプレシーフとその層化。左: $U \ne \varnothing$ および $P(\varnothing)$ 点の $P(U) = \{0, 1\}$ を含む定数プレシーフ $P$。空ではない開集合間の制限として恒等マップを使用します。セットには $1$、$2$、$2$、$2$、$2$ 要素があり、$\{a\}$ と $\{b\}$ による $\{a, b\}$ のカバーの接着に失敗します。右: 層化 $P^{\#}$ には、$1$、$2$、$2$、$4$、および $2$ 要素があります。ここで、$P^{\#}(\{a, b\})$ はすべての $4$ ペアのセットですが、$X$ は $c$ を含む最小のオープン セットであるため、$P^{\#}(X) = \{0, 1\}$ になります。 $P \to P^{\#}$ ユニットは、$\{a, b\}$ を除く各オープン セットの全単射です。
:::

最初の 2 つのインスタンスは、あらゆる空間に当てはまる事実のケースです。

::: proposition prop:shv-constant (The sheaf of the constant presheaf) {lean="none: identifying the sheafification of the constant presheaf with the sheaf of locally constant maps needs the universal property of sheafification for this pair, which is long"}
各セット $A$ について、定数プレシーフ $P_A$ の層化は定数シーフ $\underline{A}$ です。 $U$ に $n$ コンポーネントがあり、それぞれが開いている場合は、$\underline{A}(U) \cong A^n$ になります。
:::

::: proof
@sec:shv-etale、$\operatorname{Et}(P_A) = X \times A$ と $A$ ディスクリートによる。 $U$ 上の連続セクションは、局所定数関数である連続マップ $U \to A$ です。このような関数は各接続セットで定数であり、コンポーネントはオープンであるため、各コンポーネントで 1 つの値を選択することになります。
:::

$3$ ポイント上のすべての $29$ トポロジで、プログラムは、$k$ コンポーネントを含む開集合 $U$ の $|\underline{\{0, 1\}}(U)| = 2^k$ を見つけます。

## 超高層ビルの層

::: definition def:shv-skyscraper (超高層ビルの束)
$x \in X$と$A$をセットとします。 **超高層ビル束** $x_\ast A$は、$x \in U$の場合は$x_\ast A(U) = A$、$x \notin U$の場合はワンポイントセットとなります。その制限マップは $A$ のアイデンティティであり、ポイントへのマップです。
:::

::: lean def:shv-skyscraper
:::

これは束です。$x \in U$ を含むオープン セット $U$ のカバーには、$x$ を含むメンバー $U_i$ があります。 $U_i$ への制限は $A$ のアイデンティティであるため、局所性が保持され、互換性のあるファミリーがそのエントリに接着されます。 $y$ の周囲のすべての開セットに $x$ が含まれる場合、つまり $y$ が $\{x\}$ の閉包内にある場合、およびそれ以外の点にある場合、$y$ でのストークは $A$ になります。 @fig:shv-skyscraper は 2 つのインスタンスを示し、$\{1\}$ が開いているシェルピンスキー空間上では、$1_\ast A$ の両方の点にストーク $A$ があります。

::: figure fig:shv-skyscraper {fig=f6-shv-skyscraper width=0.95}
超高層ビルの束。左: 値 $A$ の $\mathbb{R}$ の $0$ にある超高層ビル層: $0 \in U$ の場合は $F(U) = A$、$0 \notin U$ の場合は $F(U)$ が点になります。その茎は $0$ の $A$ と、各 $x \ne 0$ の点です。右: スパン スペース上の $a$ にある超高層ビルの層、$|A| = 3$。セット $F(\varnothing)$、$F(\{a\})$、$F(\{b\})$、$F(\{a, b\})$、$F(X)$ には、$1$、$3$、$1$、$3$、$3$ 要素があります。 $\{a\}$ の終点は $\{a, c\}$ であるため、ストークは $a$ および $c$ の $A$、および $b$ の点です。
:::

## アーベル群の層

群のプレシーブの射を持つアーベル群の層は、カテゴリ $\mathsf{Sh}(X, \mathsf{Ab})$ を形成します。 $F^{\#}$ の構築では、茎がアーベル グループであり、細菌が点ごとに追加されるため、グループ構造が維持されます。

::: theorem thm:shv-abelian (アーベル群の層はアーベル圏を形成します)
カテゴリ $\mathsf{Sh}(X, \mathsf{Ab})$ はアーベル語 (@def:abc-abelian) です。 $\varphi \colon F \to G$ のカーネルは $U \mapsto \ker \varphi_U$ であり、そのコーカーネルはプレシーフ $U \mapsto G(U) / \varphi_U(F(U))$ のシーフ化です。カーネル、コカーネル、イメージはストークを取りながら移動し、シーケンスは各ストーク上で正確であるときに正確になります。
:::

::: proof
射の和はセクションごとに計算され、$U \mapsto F(U) \times G(U)$ は束、つまり直接和になります。カバーの各セットで $\varphi(s)$ が $0$ である場合、局所的には $0$ であるため、カーネル $\ker \varphi_U$ が束を形成し、それが $\mathsf{Sh}(X, \mathsf{Ab})$ のカーネルになります。プレシーブ商 $Q$ は、プレシーブ間のコーカーネルです。層化は左随伴であるため、コリミット (@thm:adj-preserves-limits) を保存し、$Q^{\#}$ は層間のコーカーネルです。ストークはフィルタリングされたコリミットです。アーベル群のフィルタリングされた限界と有限限界は基礎となるセットで計算されるため、それらは @thm:lim-filtered-commute によって可換となり、コリミットはコリミットと可換になります。 $Q_x \cong Q^{\#}_x$ では、$\varphi$ のカーネルとコーカーネルには、ストーク $\ker \varphi_x$ と $G_x / \varphi_x(F_x)$ があります。

$\varphi$ を単相性とするので、そのカーネルは $0$ になります。 $F$ から $G \to \operatorname{coker} \varphi$ のカーネルへの正準射は、これがアーベル群に当てはまるため、各ストークでの全単射です。つまり、@thm:shv-stalks-isoによる同型写像です。二重の意味で、エピモーフィズムはカーネルの核心です。 Exactness はイメージとカーネルを比較し、両方とも Stalks で交換するため、@thm:shv-stalks-iso は Stalks で決定します。
:::

::: lean thm:shv-abelian
:::

::: example ex:shv-abelian (層の穀粒とコーカーネル)
1. *カーネル。* $S$ を $\mathbb{R}$ の開集合上の滑らかな関数の束とし、$\partial \colon S \to S$ を導関数、つまりアーベル群の束の射とします。導関数 $0$ を持つスムーズ関数は各コンポーネントで一定であるため、$\ker \partial = \underline{\mathbb{R}}$ になります。
2. *層化のないコーカーネル。* $\mathbb{R}$ の開集合は開区間の素結合であり、各区間で滑らかな関数には滑らかな逆導関数があります。したがって、各 $\partial_U$ はオンであり、プレシーフ コーカーネルは $0$ であり、$0 \to \underline{\mathbb{R}} \to S \to S \to 0$ はすべてのオープン セットで正確です。
3. *シーフ化されたコーカーネル。* @prop:shv-exponential では、$\exp$ のプレシーフ コーカーネルは、各小さなディスク上では $0$ であり、$\mathbb{C} \setminus \{0\}$ 上の $0$ ではありません。 $\mathsf{Sh}(X, \mathsf{Ab})$ のコーカーネルは、その層化、つまり $0$ です。
:::

コーカーネルには層化が必要です。すべての茎マップがオンになっている場合でも、プレ層商は層である必要はありません。

::: proposition prop:shv-exponential (The exponential is onto only locally) {lean="none: local logarithms give exactness on stalks, but the proof that the identity of the punctured complex plane has no continuous logarithm needs a winding argument, which is long"}
$X = \mathbb{C} \setminus \{0\}$ では、$f \mapsto \exp \circ f$ を含むアーベル群 $0 \to \underline{2 \pi i \mathbb{Z}} \to C(-, \mathbb{C}) \to C(-, \mathbb{C}^\times) \to 0$ の層の順序は正確です。マップ $C(X, \mathbb{C}) \to C(X, \mathbb{C}^\times)$ はオンになっていません。
:::

::: proof
写像は加算から乗算への準同型写像です。そのカーネルは、ローカルで定数である $2 \pi i \mathbb{Z}$ の値を持つ連続関数で構成されます。茎では、$g \in C(U, \mathbb{C}^\times)$ および $x \in U$ の場合、$g$ は、$x$ の周りの小さな円盤を、半径 $|g(x)|$ の $g(x)$ の周りの円盤にマップします。そのディスク上では、$w \mapsto \log g(x) + \operatorname{Log}(w / g(x))$ は連続対数であり、右半平面上に主対数 $\operatorname{Log}$ があります。 $X$ 上の $\exp \circ f = z$ を仮定します。すると、$f(e^{it}) - it \in 2 \pi i \mathbb{Z}$は$t \in [0, 2 \pi]$で連続なので定数となります。 $t = 0$ と $t = 2 \pi$ では、$f(1) = f(1) - 2 \pi i$ となり、矛盾します。
:::

したがって、プレシーフ コーカーネルは、各小さなディスクでは $0$ であり、$X$ では $0$ ではありません。その茎が $0$ であるため、その束化は $0$ であり、$\exp$ はグローバル セクション上にありませんが、シーケンスは正確です。

::: check chk:shv-sheafification
1. $\mathbb{R}$ の有界連続関数の presheaf の sheafification は何ですか?
2. スパン空間上で、$(a_\ast A)(\{b\})$ は何で、$c$ における $a_\ast A$ の茎は何ですか?
3. 各茎上にあるアーベル群の束の射は、$\mathsf{Sh}(X, \mathsf{Ab})$ の準同型ですか?
:::
