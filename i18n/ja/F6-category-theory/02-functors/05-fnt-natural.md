---
title: 自然な変化
---

同じソースとターゲットを持つ 2 つの関手は、オブジェクトごとに比較できます。自然な変換とは、あらゆる射と可換となるような比較です。 A2が地図に使った「自然」という言葉を、空間から二重の二重まで正確に表現しています。

## 定義

::: definition def:fnt-natural (自然な変化)
$F, G \colon \mathcal{C} \to \mathcal{D}$ を関手とします。 **自然変換** $\alpha \colon F \Rightarrow G$ は、$\mathcal{C}$ の各オブジェクト $X$ に $\mathcal{D}$ の射 $\alpha_X \colon F(X) \to G(X)$ を割り当てます。これにより、各射に対して $\mathcal{C}$ の $f \colon X \to Y$ が割り当てられます。
$$ G(f) \circ \alpha_X = \alpha_Y \circ F(f) . $$
射 $\alpha_X$ は、$X$ における $\alpha$ の成分です。方程式は $f$ の自然性二乗です。
:::

::: lean def:fnt-natural
:::

@fig:fnt-naturalityの左半分は正方形を描きます。右に移動してから下に移動するか、下に移動してから右に移動すると、同じ射は $F(X) \to G(Y)$ になります。コンポーネントは一度に 1 オブジェクトずつ選択され、四角形が選択肢を結び付けます。

::: figure fig:fnt-naturality {fig=f6-fnt-naturality width=0.9}
左: $\alpha \colon F \Rightarrow G$ の射 $f \colon X \to Y$ の自然性平方。右: シングルトン マップ $\eta_X \colon X \to \mathcal{P}(X)$、$x \mapsto \{x\}$ の正方形、$\mathsf{Set}$ の恒等関手からべき乗集合関手まで。どちらのパスも $x$ を $\{f(x)\}$ に送信します。プログラムは、最大 3 つの要素を持つセット間のすべてのマップの正方形をチェックします。
:::

図の右半分が最初の例です。シングルトン マップ $\eta_X \colon X \to \mathcal{P}(X)$ は、$\mathcal{P}(f)(\{x\}) = \{f(x)\} = \eta_Y(f(x))$ 以降、自然な変換 $\eta \colon 1_{\mathsf{Set}} \Rightarrow \mathcal{P}$ を形成します。 2 番目の例は群理論からのものです。

::: proposition prop:fnt-abelianization-natural (商マップは自然です)
商マップ $q_G \colon G \to G/G'$ は、$\mathsf{Grp}$ の単位関手から $\mathsf{Grp}$ への関手として見られる、@ex:fnt-functors の関手 $G \mapsto G/G'$ への自然な変換を形成します。
:::

::: proof
$f \colon G \to H$ を準同型写像とし、$\bar f$ を誘導写像 $gG' \mapsto f(g)H'$ とします。次に、$g \in G$ ごとに $\bar f(q_G(g)) = f(g) H' = q_H(f(g))$ になります。
:::

::: lean prop:fnt-abelianization-natural
:::

自然であることは強い条件です。 $\mathsf{B}G$ の単位関手からそれ自体への自然な変換は、すべての $g$ の要素 $a \in G$ と $g a = a g$ であるため、これらは $G$ の中心を形成します。 $S_3$ の場合は、ユニットが 1 つあります。マップのほとんどのファミリーは自然なものではありません。

## ダブルデュアル

A2は評価写像$E_V \colon V \to V^{**}$、$E_V(v)(\varphi) = \varphi(v)$を定義し、$V$が有限次元の場合（A2、@thm:dual-double-dual）は同型であることを証明した。 double Dual は共変関手 $\mathsf{Vect}_K \to \mathsf{Vect}_K$ です。これは 2 回適用された双対空間関手であり、$T$ を $T'' = (T')'$ に送信します。

::: theorem thm:fnt-double-dual (ダブルデュアルは自然です)
マップ $E_V$ は、$\mathsf{Vect}_K$ の単位関数から double 双対関数への自然な変換 $E$ を形成します。有限次元の空間では、各 $E_V$ は同型写像です。
:::

::: proof
$T \colon V \to W$ を線形、$v \in V$ および $\varphi \in W^{*}$ とします。それから
$$ T''(E_V(v))(\varphi) = E_V(v)(T'(\varphi)) = (\varphi \circ T)(v) = \varphi(T v) = E_W(T v)(\varphi) . $$
つまり、$T'' \circ E_V = E_W \circ T$。 2 番目の主張は A2 の定理です。
:::

::: lean thm:fnt-double-dual
:::

@fig:fnt-double-dual はマップ $\mathbb{Q}^2 \to \mathbb{Q}^3$ の正方形を描画し、プログラムはそれをベクトルと関数でチェックします。

::: figure fig:fnt-double-dual {fig=f6-fnt-double-dual width=0.6}
線形マップ $A \colon \mathbb{Q}^2 \to \mathbb{Q}^3$ の正方形 $A'' \circ E_V = E_W \circ A$。プログラムは、テスト ベクトル $v$ と $\mathbb{Q}^3$ 上の関数グリッド $\varphi$ について、両方のパスが同じ番号 $\varphi(Av)$ を与えるかどうかをチェックします。
:::

有限次元の空間もその双対と同型ですが、同型を選択することは自然ではありません。 $V$ と $V^{*}$ を比較するには、それぞれに 1 つの関手が必要で、$V \mapsto V^{*}$ は反変です。同型写像には共変形式があります: $T \colon V \to W$ を $(T')^{-1} \colon V^{*} \to W^{*}$ に送信します。この場合、自然族 $\theta_V \colon V \to V^{*}$ は、各同型 $T \colon V \to W$ に対して $\theta_W \circ T = (T')^{-1} \circ \theta_V$、つまり $T' \circ \theta_W \circ T = \theta_V$ を満たさなければなりません。

::: theorem thm:fnt-no-natural-dual (双対には自然な同型性はありません)
$\mathcal{V}$ を、$\mathbb{Q}$ 上の有限次元のベクトル空間とその同型写像の圏とする。 $\mathcal{V}$ のすべての同型 $T \colon V \to W$ に対して、$T' \circ \theta_W \circ T = \theta_V$ との同型 $\theta_V \colon V \to V^{*}$ のファミリーは存在しません。
:::

::: proof
このような家族が存在するとします。 $V = W = \mathbb{Q}$ と $T(x) = 2x$ を考えてみましょう。 $\psi \in V^{*}$、$T'(\psi) = \psi \circ T = 2\psi$用。したがって、$v \in V$ の場合は、
$$ T'(\theta_V(T v)) = 2\, \theta_V(2v) = 4\, \theta_V(v) . $$
自然性は $4\, \theta_V(v) = \theta_V(v)$ を与えるため、$v$ ごとに $\theta_V(v) = 0$ になります。したがって、$\theta_V$ は同型ではなく、矛盾です。
:::

::: lean thm:fnt-no-natural-dual
:::

証明では 1 つの空間と 1 つのスカラーを使用します。双一次形式 $B(v, w) = \theta_V(v)(w)$ に関して、自然性は、すべての同型 $T$ に対して $B(Tv, Tw) = B(v, w)$ となり、スカラー $2$ は $B$ に $4$ を乗算することを示します。これは、地図 $V \to V^{*}$ が「根拠に依存する」という A2 の発言の正確な形式です。

## 決定要因

$n \ge 1$ にしましょう。一般的な線形群は関手 $\mathrm{GL}_n \colon \mathsf{CRing} \to \mathsf{Grp}$ を与えます。逆関数を使用して $R$ 上の $n \times n$ 行列のグループ $\mathrm{GL}_n(R)$ に $R$ を送信し、各エントリに $f$ を適用するマップにリング準同型 $f$ を送信します。ユニットのグループは関手 $\mathsf{CRing} \to \mathsf{Grp}$、$R \mapsto R^{\times}$ を与え、$f$ がユニットに制限されます。

::: proposition prop:fnt-determinant (決め手は自然なもの)
マップ $\det_R \colon \mathrm{GL}_n(R) \to R^{\times}$ は、$\mathrm{GL}_n$ から単位の関子への自然な変換を形成します。
:::

::: proof
各 $\det_R$ は、$\det(AB) = \det A \det B$ による群の準同型であり、$\det A \det A^{-1} = 1$ 以降、$R^{\times}$ の値を取ります。行列式は、整数係数を持つエントリの多項式、つまり A1 の順列の合計です。環準同型 $f$ は、和、積、整数を尊重します。したがって、$f(\det A) = \det f(A)$、$f(A)$ は $f$ をエントリに適用します。
:::

::: lean prop:fnt-determinant
:::

@fig:fnt-determinant は、$f \colon \mathbb{Z} \to \mathbb{Z}/5$ の正方形を描画します。

::: figure fig:fnt-determinant {fig=f6-fnt-determinant width=0.6}
リダクション $f \colon \mathbb{Z} \to \mathbb{Z}/5$ の行列式 2乗 $\det \circ \mathrm{GL}_2(f) = f^{\times} \circ \det$。エントリを削減してから行列式を取得すると、行列式を取得してから削減した場合と同じ $\mathbb{Z}/5$ の単位が得られます。プログラムは、$-3$ と $3$ の間にエントリがある $\mathrm{GL}_2(\mathbb{Z})$ のすべての行列についてこれをチェックします。
:::

## 自然同型

::: definition def:fnt-natural-iso (自然同型性)
各コンポーネント $\alpha_X$ が同型である場合、自然変換 $\alpha \colon F \Rightarrow G$ は **自然同型** です。次に、$F \cong G$と書きます。
:::

::: lean def:fnt-natural-iso
:::

二重双対マップは、有限次元の空間上の自然な同型写像です。同型のテストは一度に 1 つのオブジェクトであり、逆変換は余分な作業なしで自然に行われます。

::: theorem thm:fnt-componentwise-iso (自然同型写像の逆)
$\alpha \colon F \Rightarrow G$ を自然な変換とします。したがって、$\alpha$ は、各 $X$ に対して $\beta_X \circ \alpha_X = 1_{F(X)}$ および $\alpha_X \circ \beta_X = 1_{G(X)}$ による自然変換 $\beta \colon G \Rightarrow F$ が存在する場合に、まさに自然同型写像となります。
:::

::: proof
このような $\beta$ が存在する場合、各 $\alpha_X$ は逆の $\beta_X$ を持ちます。逆に、各 $\alpha_X$ を同型とし、$\beta_X = \alpha_X^{-1}$ とします。 $f \colon X \to Y$ の場合、左側の $\alpha_Y^{-1}$ と右側の $\alpha_X^{-1}$ で正方形の $G(f) \circ \alpha_X = \alpha_Y \circ F(f)$ を構成します。これにより、$\beta$ の自然性二乗である $\alpha_Y^{-1} \circ G(f) = F(f) \circ \alpha_X^{-1}$ が得られます。
:::

::: lean thm:fnt-componentwise-iso
:::

## 自然な変換のリスト

有限カテゴリの関手間で、自然な変換をリストできます。有限の原点集合 $\mathcal{D}(F(x), G(x))$ から各オブジェクトのコンポーネントを選択し、すべての正方形が交換する選択肢を保持します。

::: algorithm alg:fnt-natural (F から G への自然な変換をリストします。)
1. $a_x \in \mathcal{D}(F(x), G(x))$ の選択肢ごとに、各オブジェクト $x$ に 1 つずつ
2. |各 $f \colon x \to y$ の $G(f) \circ a_x = a_y \circ F(f)$ の場合、$(a_x)$ を出力
:::

::: lean alg:fnt-natural
:::

```go file=examples/F6/functors/functors.go region=natural
var out [][]int
a := make([]int, C.Objects)
var choose func(x int)
choose = func(x int) {
    if x == C.Objects {
        for f := range C.Src {
            s, t := C.Src[f], C.Tgt[f]
            if D.Comp[G.Mor[f]][a[s]] != D.Comp[a[t]][F.Mor[f]] {
                return // the naturality square of f does not commute
            }
        }
        out = append(out, append([]int{}, a...))
        return
    }
    for _, m := range D.Hom(F.Ob[x], G.Ob[x]) {
        a[x] = m
        choose(x + 1)
    }
}
choose(0)
```

検索ではあらゆる選択肢が試行されるため、検索時間はホームセットのサイズの積になります。テスト `TestCenterAsNaturalTransformations` は、$\mathsf{B}G$ の単位関手からそれ自体への自然な変換をリストします。$S_3$ には $1$ があり、中心の次数である $\mathbb{Z}/4$ には $4$ があります。関数 `SetNats` は、2 つの関手間の有限セットへの自然変換をカウントします。ここで、コンポーネントは有限セットのマップです。

::: check chk:fnt-natural
1. マップ $f \colon \{1, 2\} \to \{a\}$ と要素 $1$ の $\eta \colon 1_{\mathsf{Set}} \Rightarrow \mathcal{P}$ の自然性平方を書き込みます。
2. アイデンティティ マップ $X \to X$ のファミリーは、$1_{\mathsf{Set}}$ からそれ自体への自然な変換ですか?マップのファミリー $X \to \{\ast\}$ は、$1_{\mathsf{Set}}$ から値 $\{\ast\}$ の定数関手への自然な変換ですか?
3. 行 $(2, 1)$、$(1, 1)$、および $f \colon \mathbb{Z} \to \mathbb{Z}/5$ を持つ行列の行列式平方の両方のパスを計算します。
:::
