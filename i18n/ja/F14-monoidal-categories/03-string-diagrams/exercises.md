---
title: 演習
---

::: exercise exr:strd-layers {level=1}
ボックス $m \colon a \, a \to a$ と $i \colon () \to a$ を取り出します。各式の図を描き、$m \circ (m \otimes 1)$、$m \circ (i \otimes m)$、$(m \otimes 1) \circ (1 \otimes i \otimes 1)$というレイヤーのリストとして記述します。複数のリストを持っているのはどれですか?
:::

::: exercise exr:strd-formula {level=1}
$f \colon a \to b \, b$、$g \colon b \to ()$、$h \colon b \to a$とします。各リストの境界線にある単語を見つけて、絵を描き、式を書きます。

1. $((), f, ())$、$((), g, b)$、$((), h, ())$。
2. $(a, f, ())$、$((), f, b \, b)$、$(b, g, b \, b)$。
3. $((), h, b)$、$(a, g, ())$、$((), f, ())$。
:::

::: exercise exr:strd-orders {level=1}
1. 2 つの列には 2 つと 3 つのボックスがあり、各ボックスには上と下に 1 つのストランドがあります。この絵には何層の図が含まれていますか?それらを左と右の文字 L と R の単語としてリストします。
2. 3 つの列には、同じ種類のボックスが 1、1、2 つあります。今何人いますか？
:::

::: exercise exr:strd-equal {level=1}
$f, g \colon a \to a$ と $e \colon a \to ()$ とします。ソース $a \, a$ を含むこれら 6 つの図のうち、同等のものはどれですか?

1. $((), f, a)$、$(a, g, ())$。
2. $(a, g, ())$、$((), f, a)$。
3. $((), g, a)$、$(a, f, ())$。
4. $((), f, a)$、$((), g, a)$。
5. $((), e, a)$、$((), f, ())$。
6. $(a, f, ())$、$((), e, a)$。
:::

::: exercise exr:strd-floating {level=2}
$s \colon () \to ()$ を $\Sigma$ のボックスとし、$f \colon p \to q$ を任意のボックスとします。

1. $(s \cdot q) \circ f \sim f \circ (s \cdot p)$ を表示し、右側の $s$ も同様に表示します。
2. 各文字 $a$ に対して $s \cdot a \not\sim a \cdot s$ であることを示します。
3. $p = ()$ または $q = ()$ にしましょう。それを示してから、$(s \cdot q) \circ f \sim (q \cdot s) \circ f$。
:::

::: exercise exr:strd-subsets {level=2}
$\Sigma$ に 1 つの文字 $a$ と 1 つのボックス $i \colon () \to a$ があるものとします。 $n$ の文字を含む単語には $a^n$ と書きます。

1. レイヤー $(a^j, i, a^k)$ は、番号 $j$ で記録されます。隣接する 2 つの数字について、原則として交換手を書きます。
2. 各図が、番号 $j_1 < j_2 < \dots$ が増加する図と同等であることを示します。
3. $\mathcal{D}(\Sigma)$ がまさに $\binom{n}{m}$ 射 $a^m \to a^n$ を持つことを示します。
:::

::: exercise exr:strd-discrete {level=2}
1. $\Sigma$ には 1 つの文字があり、ボックスはありません。 $\mathcal{D}(\Sigma)$ には恒等射しか存在しないことを示します。どのモノイドですか?
2. 各署名について、$\mathcal{D}(\Sigma)$ のすべての同型が恒等であることを示します。
3. 署名 $\Sigma$ を与え、$\mathcal{D}(\Sigma \mid R)$ が 2 つの異なるオブジェクト間で同型を持つように $R$ をルールします。
:::

::: exercise exr:strd-mirror {level=2}
$m$ と $i$ が @ex:strd-monoid のルールを満たすようにします。

1. 3 つのルールのうち、鏡像となるのはどれですか?どっちが場所を変えますか？
2. ボックス $z \colon a \to a$ は $m \circ (z \otimes 1) = z \circ m$ を満たします。 $z = m \circ (z i \otimes 1)$ を証明してください。次に、このステートメントの鏡像を書きます。
3. パーツ2を裏返します。コモノイドから何が得られるでしょうか？
:::

::: exercise exr:strd-functor-image {level=2}
$(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{C}'$ を強力なモノイド関手とし、$X$ を $\mathcal{C}$ における $\Sigma$ の代入とします。括弧で囲まれた単語 $v$ の場合、$\varphi_v \colon v(FX) \to F(v(X))$ を @sec:mlch-functors の標準マップとし、$FX$ にはオブジェクト $F(X_a)$ が含まれます。

1. $FX$ が $\mathcal{C}'$ の割り当てになるように、ボックス $f$ の $(FX)_f$ を定義します。
2. 各図 $d$ の $\varphi_w \circ d_{v, w}(FX) = F(d_{v, w}(X)) \circ \varphi_v$ を表示します。
3. 推論: $X$ に当てはまる 2 つの図の間の方程式は、$FX$ にも当てはまります。
:::

::: exercise exr:strd-composite {level=2}
@ex:strd-nestedには、$\eta'' = (R \eta' L) \circ \eta$と$\varepsilon'' = \varepsilon' \circ (L' \varepsilon R')$を書きます。 $(\varepsilon'' L' L) \circ (L' L \eta'')$の絵を描きます。それが$L' L$の正体であることを動きとジグザグ方程式で証明してください。
:::

::: exercise exr:strd-random {level=2 compute=true}
@alg:strd-classのプログラムを書きます。ソース $a \, a \, a$ を使用してランダム図のクラスのサイズを計算します。まず、$a \to a$、$a \, a \to a$、$a \to a \, a$ という種類の 8 つのボックスのリストを 100 個取得します。次に、$a \to a$、$a \, a \to a$、$() \to a$、$a \to ()$ という種類の 6 つのボックスのリストを 100 個取得します。最大クラスを $8!$ および $6!$ と比較します。
:::

::: exercise exr:strd-lean {level=2 lean=true}
厳密ではないモノイド カテゴリについて、Leanの 4 つのボックスの法則を証明します。カーソルをプルーフに置き、ウィジェットの写真を見てください。

```lean
import Mathlib.CategoryTheory.Monoidal.Category
import Mathlib.Tactic.Widget.StringDiagram

open CategoryTheory MonoidalCategory

example {C : Type*} [Category C] [MonoidalCategory C] {A B D A' B' D' : C}
    (f : A ⟶ B) (g : B ⟶ D) (h : A' ⟶ B') (k : B' ⟶ D') :
    (f ▷ A' ≫ B ◁ h) ≫ (g ▷ B' ≫ D ◁ k) = (f ≫ g) ▷ A' ≫ D ◁ (h ≫ k) := by
  sorry
```
:::

::: exercise exr:strd-mates {level=3}
$L, L', L'' \colon \mathcal{C} \to \mathcal{D}$ に、単位 $\eta, \eta', \eta''$ と単位 $\varepsilon, \varepsilon', \varepsilon''$ をもつ正しい随伴 $R$、$R'$、$R''$ があるとします。 $\theta \colon L \Rightarrow L'$ の *メイト* は $\hat\theta = (R \varepsilon') \circ (R \theta R') \circ (\eta R') \colon R' \Rightarrow R$ です。

1. $\hat\theta$を描きます。 $1_L$ のメイトが $1_R$ であることを示します。
2. $\theta' \colon L' \Rightarrow L''$ にしましょう。 $\theta' \circ \theta$ のメイトが $\hat\theta \circ \hat\theta'$ であることを示します。
3. $\theta \mapsto \hat\theta$ が全単射であることを示します。 1 つの関手の 2 つの左随伴関数が同型であると推定します。
:::

::: exercise exr:strd-trees {level=3}
$\Sigma$ に文字 $a$ とボックス $m \colon a \, a \to a$ を持たせ、$R$ に結合法則のみを持つようにします。 $\mathcal{D}(\Sigma \mid R)$ が $k, n \ge 1$ に対して正確に $\binom{k - 1}{n - 1}$ 射 $a^k \to a^n$ を持つことを示します。
:::

::: exercise exr:strd-cancel {level=3}
1. $d$ と $e$ を $\Sigma$ 上の並列図とし、$a$ を $d \cdot a \sim e \cdot a$ の文字とします。 $d \sim e$ を表示します。
2. $h \otimes 1_A = k \otimes 1_A$ のような射 $h \neq k$ とオブジェクト $A$ を持つモノイダル圏を見つけます。
:::

::: exercise exr:strd-normal-form {level=4 source=delpeuchvicary2022}
1. $\Sigma$ をソースもターゲットも空のシグネチャとし、$d$ をダイアグラムとします。交換移動は、@eq:strd-move の最初のペアから 2 番目のペアへの方向にのみ使用してください。このような動きの各シーケンスが終了し、最後の図が $d$ のクラスにのみ依存することを示します。
2. 任意の署名上の接続図についても同じことを証明します。
:::

## それについて話してください

- 教えてください。テーブルに 2 枚のコインを置いて、2 つのスカラーに対して $s \circ t = t \circ s$ となる理由を友達に説明してください。次に、コインがテーブルの横にある糸を通過できない理由を説明します。
- 本によっては下から上に絵を描くものもあります。この章のどの定理とどの数値が変わるでしょうか?
- プロジェクト: Go パッケージを拡張して、モノイドの規則に従ってレイヤーも置き換えます。 5 枚の葉を持つ 2 本の木が等しいという証明を探して、各ステップを描画します。
