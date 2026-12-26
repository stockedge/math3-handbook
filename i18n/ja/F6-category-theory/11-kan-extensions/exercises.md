---
title: 演習
---

::: exercise exr:kan-restriction-functor {level=1}
$K \colon \mathcal{C} \to \mathcal{D}$ を関数とします。 $K^\ast(S) = S \circ K$ と $K^\ast(\beta) = \beta K$ が、@def:fnt-horizontal のひげを持つ関手 $K^\ast \colon [\mathcal{D}, \mathcal{E}] \to [\mathcal{C}, \mathcal{E}]$ を定義していることを示します。 $G$ セットのサブグループ $H$ への制限が関手であると推定します。
:::

::: exercise exr:kan-colimit-point {level=1}
$\mathcal{C}$ を 3 つのオブジェクトの離散カテゴリとし、$F \colon \mathcal{C} \to \mathsf{Set}$ が $2$、$3$、および $4$ 要素を含むセットを取るようにします。 $! \colon \mathcal{C} \to \mathsf{1}$ に沿って $\operatorname{Lan}_{!} F$ と $\operatorname{Ran}_{!} F$ をそのサイズとともに計算し、単位とカウントを与えます。
:::

::: exercise exr:kan-trivial-induced {level=1}
簡単なアクションで $H$ を $X$ に作用させます。 $G$ が剰余類のみに作用する $G \times_H X \cong G/H \times X$ を示します。 $S_3$ および $|X| = 3$ の $H = \{e, (1\,2)\}$ については、要素と軌道をカウントします。
:::

::: exercise exr:kan-comma-identity {level=1}
$(d, 1_d)$ が $(1_{\mathcal{D}} \downarrow d)$ の終端オブジェクトであり、$(d, 1_d)$ が $(d \downarrow 1_{\mathcal{D}})$ の初期オブジェクトであることを示します。 @eq:kan-pointwise によって、各 $F \colon \mathcal{D} \to \mathcal{E}$ の $\operatorname{Lan}_{1} F \cong F \cong \operatorname{Ran}_{1} F$ を推定します。
:::

::: exercise exr:kan-induced-orbits {level=2}
$H \le G$ と $X$ を $H$ セットとします。 $[g, x] \mapsto H x$ が $G \times_H X$ の $G$ 軌道から $X$ の $H$ 軌道への全単射を与えることを示します。 $G$ の $[e, x]$ のスタビライザーが $H$ の $x$ のスタビライザーであることを示します。 $G \times_H X$ は、$H$ 軌道 $H x$ ごとに 1 つずつ、$G$ セット $G/H_x$ の素和集合であると推定し、@prop:kan-counts の最初のカウントを推定します。
:::

::: exercise exr:kan-coinduced {level=2}
$H = \{e, (1\,2)\}$ を $S_3$ に置き、$X = \{0, 1\}$ と $(1\,2)$ をスワップとして機能させます。 $\operatorname{Hom}_H(S_3, X)$ の要素をリストし、それらの要素上の $S_3$ の軌道とそのサイズを求めます。
:::

::: exercise exr:kan-discrete-inclusion {level=2}
$K$ を $\mathsf{2}$ 内の離散カテゴリ $\{0, 1\}$ の包含とし、$F(0) = A$ および $F(1) = B$ とします。 $\operatorname{Lan}_K F$ と $\operatorname{Ran}_K F$ を射 $0 \to 1$ の値を使用して @eq:kan-pointwise で計算します。 Give the sizes for $|A| = 2$ and $|B| = 3$.
:::

::: exercise exr:kan-discrete-presheaf {level=2}
Let $\mathcal{C}$ be a discrete category. $\operatorname{el}(P)$ が $\mathcal{C}$ 上の各プレシーフ $P$ に対して離散であることを示します。 @thm:kan-density から、$P$ が表現可能なプレシーブの共積であることを推測し、それが使用する $\mathsf{y}(c)$ のコピーの数を言います。
:::

::: exercise exr:kan-end-nat-compute {level=2}
$F(0) = \{0, 1\}$、$F(1) = \{0\}$、$G(0) = G(1) = \{0, 1\}$、$G(u)$ を ID とする $F, G \colon \mathsf{2} \to \mathsf{Set}$ とします。 @eq:kan-end-nat の終わりを $\prod_c \operatorname{Hom}(F(c), G(c))$ のサブセットとして計算します。この製品には何家族が含まれており、最終的には何家族になりますか?
:::

::: exercise exr:kan-adjoint-pointwise {level=3}
$\mathcal{C}$ を小さく、$\mathcal{D}$ を局所的に小さく、$\mathcal{E}$ を共完全とする。 Use @thm:kan-pointwise to build a functor $\operatorname{Lan}_K \colon [\mathcal{C}, \mathcal{E}] \to [\mathcal{D}, \mathcal{E}]$.それが $K^\ast$ に左随伴であることを示し、したがって、この @thm:kan-adjoint の場合を直接証明します。
:::

::: exercise exr:kan-ran-pointwise {level=3}
$(d \downarrow K)$ 上の円錐 $\rho^d$ とカウントを使用して、$\operatorname{Ran}_K F$ の点ごとの公式を詳しく述べます。 @thm:kan-pointwise の証明を段階的に二重化して証明し、それぞれの合成を確認します。
:::

::: exercise exr:kan-density-covariant {level=3}
$\mathcal{C}$ を小さいものとし、$F \colon \mathcal{C} \to \mathsf{Set}$ を関数とします。 $F$ が、共変米田補題 (@cor:yon-covariant) によって与えられるココネを使用して、$\operatorname{el}(F)^{\mathrm{op}}$ 上の関手 $\operatorname{Hom}(c, -)$ の極限であることを示します。
:::

::: exercise exr:kan-yoneda-unique {level=3}
$\mathcal{C}$ を小さくし、$\mathcal{E}$ を局所的に小さく共完全なものとする。 @thm:kan-yoneda-extension のパート 2 を @eq:kan-realization から $e$ までのココネの記述によって証明します。次に、$F \mapsto \operatorname{Lan}_{\mathsf{y}} F$ と $L \mapsto L \circ \mathsf{y}$ が、$[\mathcal{C}, \mathcal{E}]$ と、コリミットを保存する関手の圏 $[\mathcal{C}^{\mathrm{op}}, \mathsf{Set}] \to \mathcal{E}$ との間の等価性を与えることを示します。
:::

::: exercise exr:kan-prove-adjoints {level=3}
@thm:kan-adjoints の証明を完了してください。 $\beta_Y = S(\varepsilon_Y) \circ \alpha_{G(Y)}$ が $Y$ で自然であること、$\beta F \circ A \eta = \alpha$ であること、および $\beta' F \circ A \eta = \alpha$ を含む各 $\beta'$ が $\beta$ に等しいことを示します。
:::

::: exercise exr:kan-realization {level=4 source=kan1958}
Kan の論文では、現在彼の名前を冠している拡張機能が紹介されています。 @thm:kan-yoneda-extension を使用して、単純セットの実現を、要素のカテゴリに対する標準単純のコリミットとして記述します。単純集合 $\mathsf{y}([n])$ の実現が標準 $n$ シンプレックスであり、その実現が特異複合体に左随伴であることを示します。
:::

::: exercise exr:kan-nerve {level=4 source=riehl2016}
$F$ が $[n]$ をカテゴリとしてチェーン $\{0 < 1 < \dots < n\}$ に送信するようにします。 @thm:kan-yoneda-extension の関手 $R$ が神経であり、それが完全に忠実であることを示してください。概要として、単体セットの $\operatorname{Lan}_{\mathsf{y}} F$ を説明します。これは、その $1$ 単体によって生成されるカテゴリであり、各 $2$ 単体に対して 1 つのリレーションを持ちます。
:::

::: exercise exr:kan-compute {level=2 compute=true}
パッケージ `kan` では、$\mathcal{C}$ を並列ペア $u, v \colon 0 \to 1$ とし、$\mathcal{D}$ を @sec:kan-compute のコーン ポイント $2$ を追加したカテゴリとします。ランダム マップ $F(u), F(v) \colon F(0) \to F(1)$ の場合、$\operatorname{Lan}_K F$ と $\operatorname{Ran}_K F$ を計算します。 $2$ の Lan が `finlim.Coequalizer` と一致することを確認し、$2$ の Ran に要素が 1 つある理由を説明します。
:::

::: exercise exr:kan-lean {level=2 lean=true}
Mathlib では、`L.lan` は関手としての `L` に沿った左 Kan 拡張であり、`(Functor.whiskeringLeft C D H).obj L` は制限 $L^\ast$ です。 @thm:kan-adjointの付加物は`Functor.lanAdjunction`です。この形で存在することを証明してください。

```lean
import Mathlib.CategoryTheory.Functor.KanExtension.Adjunction
open CategoryTheory

example {C D H : Type*} [Category C] [Category D] [Category H] (L : C ⥤ D)
    [∀ F : C ⥤ H, L.HasLeftKanExtension F] :
    Nonempty (L.lan ⊣ (Functor.whiskeringLeft C D H).obj L) := by
  sorry
```
:::

::: lean exr:kan-lean
:::

## それについて話してください

- 「拡張」という言葉は、$\operatorname{Lan}_K F$ が $K$ に沿って $F$ と一致することを示唆しています。いつそうなるかを議論し、$\eta$ が同型ではない小さな例を見つけてください。
- セット上のフリー グループなど、別のボリュームから概念を選択し、それを Kan 拡張として書いてみます。
- 小規模プロジェクト: パッケージ `kan` を使用して、$S_4$ のサブグループの誘導および共誘導 $G$ セットを計算し、そのサイズを @prop:kan-counts と比較します。
