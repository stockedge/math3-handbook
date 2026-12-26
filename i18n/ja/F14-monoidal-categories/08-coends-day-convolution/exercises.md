---
title: 演習
---

::: exercise exr:cody-constant {level=1}
$\mathcal{C}$ を小さくし、$D \colon \mathcal{C} \to \mathcal{E}$ を限界と限界を持つ圏への関手とする。最初の変数に依存しない関手である $T(c', c) = D(c)$ を置きます。 $\int^c T(c, c) = \operatorname{colim} D$ と $\int_c T(c, c) = \lim D$ を表示します。
:::

::: exercise exr:cody-end-hom {level=1}
1 つの矢印 $f \colon 0 \to 1$ と @sec:cody-co-yoneda の関手 $F$ を持つカテゴリを取得します。 $G(0) = \{1, 2, 3\}$ と $G(1) = \{m, n\}$ を $f 1 = f 2 = m$ と $f 3 = n$ にしましょう。末尾の$\int_c \mathsf{Set}(F(c), G(c))$を記述し、その要素を数えます。
:::

::: exercise exr:cody-cauchy-product {level=1}
1. 有限セットの 2 つのシーケンスのサイズは $(1, 2, 1)$ および $(1, 1, 0, 3)$ で、その後に空のセットが続きます。製品 @eq:cody-cauchy-product のサイズを計算します。
2. 次数 $3$ の要素を与える $(i, j)$ のペアはどれですか?
:::

::: exercise exr:cody-idempotents {level=1}
$M$ を、それ自体に対する集合 $\{1, 2\}$ のすべてのマップのモノイドとする。その冪等を見つけます。 1 つのオブジェクトと準同型 $M$ を持つ圏のカルービ エンベロープを同値まで記述します。
:::

::: exercise exr:cody-ring-tensor {level=2}
$R$ をリングとし、1 つのオブジェクト $\ast$ を持つカテゴリとして見ます。 $M$ を右側のモジュール、$N$ を左側のモジュールとします。 $T(\ast, \ast) = M \otimes_{\mathbb{Z}} N$ を入力します。ここで、$r \in R$ は、$m \otimes n \mapsto m r \otimes n$ によって最初の変数に作用し、$m \otimes n \mapsto m \otimes r n$ によって 2 番目の変数に作用します。アーベル群の $T$ の共終端が $M \otimes_R N$ であることを示します。
:::

::: exercise exr:cody-loops-group {level=2}
$G$ を群、$\mathcal{C} = \mathsf{B}G$、$F$ を左 $G$ 集合 $X$ の関手とする。

1. $\int^x F(x) \times \mathcal{C}(x, x)$ が、アクション $f \cdot (s, k) = (f s, f k f^{-1})$ の $X \times G$ 上の $G$ の軌道のセットであることを示します。
2. $X$ に 1 つのポイントがある場合は何ですか? $G = S_3$ について数えます。
3. $X = \{1, 2, 3\}$ の $1$ と $2$ を入れ替える 2 つの要素を持つグループで数えます。
:::

::: exercise exr:cody-matrices {level=2}
$A$ と $B$ をセットとし、恒等射のみを持つ圏として見ます。 $A$ から $B$ までのプロ関手とその構成を集合の行列として記述します。右随伴物を持つのはどれですか?
:::

::: exercise exr:cody-projective {level=2}
$R$ をリングとし、$\mathcal{C}$ を適切なモジュール $R^n$、$n \ge 0$ のカテゴリとします。 $(R^n, e) \mapsto e(R^n)$ が $\operatorname{Kar}(\mathcal{C})$ から有限生成射影右モジュールのカテゴリと等価であることを示します。
:::

::: exercise exr:cody-double-dual {level=2}
$K$ スペースの場合は、$V^* = \operatorname{Hom}_K(V, K)$ と書き込みます。全単射 $\operatorname{Hom}_K(V, \operatorname{Hom}_K(U, K)) \cong \operatorname{Hom}_K(U, \operatorname{Hom}_K(V, K))$ と微積分を使用して、自然変換 $V \to V^{**}$ が $K$ と全単射でセットを形成することを示します。 $1 \in K$ に属するものはどれですか?
:::

::: exercise exr:cody-unit {level=2}
$J * F \cong F$ を @sec:cody-co-yoneda のルールで表示し、各ステップのルールに名前を付けます。チェーンを通して要素 $1_I * x$ をたどります。
:::

::: exercise exr:cody-compute {level=2 compute=true}
有限カテゴリ $\mathcal{C}$ と有限セットの $W \otimes_{\mathcal{C}} F$ を計算するプログラムを作成します。すべてのペアから開始して、$(w f, x)$ と $(w, f x)$ のクラスを結合します。 @sec:cody-opening と @sec:cody-co-yoneda の例でテストしてください。次に、$S_4$ が $\{1, 2, 3, 4\}$ の 2 つの要素を持つサブセットのセット $X$ に対して動作し、$x g = g^{-1} x$ が正しいアクションであるとします。 $X \times_{S_4} X$ には要素がいくつあり、それらは何を意味しますか?
:::

::: exercise exr:cody-lean {level=2 lean=true}
@thm:cody-co-yoneda のパート 1 をLeanで、カウエッジを使用した形式で証明します。

```lean
import Mathlib.CategoryTheory.Types.Basic
open CategoryTheory

example {C : Type*} [Category C] (F : C ⥤ Type*) (a : C) {Z : Type*}
    (v : ∀ x, (x ⟶ a) → F.obj x → Z)
    (hv : ∀ x y (g : x ⟶ y) (h : y ⟶ a) (s : F.obj x),
      v x (g ≫ h) s = v y h (F.map g s)) :
    ∃! u : F.obj a → Z, ∀ x (h : x ⟶ a) (s : F.obj x),
      u (F.map h s) = v x h s := by
  sorry
```
:::

::: exercise exr:cody-rooted-trees {level=3}
有限集合 $U$ 上の *ルート付きツリー* は、頂点 $U$ と選択された頂点 (ルート) を持つツリーです。 $T(U)$ を $U$ 上のルート付きツリーのセットとし、$E(T)(U)$ を各ブロックにルート付きツリーを持つ $U$ の *forests*: パーティションのセットとする。 $|U| = 1$ の場合は $X(U)$ に 1 つの要素があり、そうでない場合は要素がありません。

1. $T \cong X * E(T)$を表示します。
2. $t_n$ と $f_n$ を、$n$ 点上の根のある木の数と森林の数とする。 $t_1, \ldots, t_n$ と $f_0, \ldots, f_{n - 1}$ から $f_n$ の式を求めます。 $t_1, \ldots, t_4$を計算します。
:::

::: exercise exr:cody-morita {level=3}
$R$ と $S$ をリングとし、$\Phi$ を右側の $R$ モジュールから右側の $S$ モジュールまでの、逆の $\Psi$ と等価なものとします。どちらも添加物です。 $\Phi \cong - \otimes_R P$、$\Psi \cong - \otimes_S Q$、$P \otimes_S Q \cong R$、$Q \otimes_R P \cong S$ を持つバイモジュール $P$ と $Q$ があることを示します。 (@thm:mrt-moritaと比較してください。)
:::

::: exercise exr:cody-graded-hom {level=3}
$G$ をグループとします。 $G$ グレードのスペースの場合は、$(V * W)_c = \bigoplus_{a b = c} V_a \otimes W_b$ にします。

1. $\operatorname{Hom}(V * W, Z) \cong \operatorname{Hom}(V, [W, Z])$ で段階的な空間 $[W, Z]$ を検索し、$V$ で自然にします。反対側にも内部ホーンを見つけます。
2. $G$ を有限とし、すべての $W_b$ を有限次元とします。 $[W, Z] \cong Z * W^{\vee}$ を $(W^{\vee})_a = (W_{a^{-1}})^*$ で表示します。
:::

::: exercise exr:cody-monoidal-adjunction {level=4 source=imkelly1986}
@thm:cody-day-universal のパート 1 の状況では、$\mathcal{A}$ のプリシーフである $N(Z) = \mathcal{E}(F(-), Z)$ を実行します。 $N$ が緩やかなモノイド関手であること、$\widehat{F}$ が $N$ に左随伴であること、および単位とカウント単位がモノイド変換であることを示します。 $N$の構造図を式で求めます。
:::

## それについて話してください

- *教えてください。* $M \otimes_R N$、関手の極限、および 2 つの関係の合成が 1 つの構造の場合である理由を友達に説明してください。
- $\int^c$ と合計の比較はどこで終わるのでしょうか?
- プロジェクト: サイクルの種類をパッケージ `species` に追加し、最大 6 点のセットで順列をそのサイクルに分割する $\operatorname{Per} \cong E(\operatorname{Cyc})$ をチェックします。
