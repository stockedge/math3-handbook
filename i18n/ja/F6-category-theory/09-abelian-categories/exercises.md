---
title: 演習
---

::: exercise exr:abc-module-zero {level=1}
$R$をリングとします。ゼロモジュールが $\mathsf{Mod}_R$ のゼロオブジェクトであり、@def:abc-zero のゼロ射 $M \to N$ が写像 $m \mapsto 0$、群 $\operatorname{Hom}(M, N)$ のゼロであることを示します。次に、単位を持つ可換環の圏にはゼロオブジェクトがないことを示します。
:::

::: exercise exr:abc-kernel-equalizer {level=1}
$\mathcal{C}$ をオブジェクトがゼロのカテゴリとする。 $k \colon K \to X$ が $f$ と $0$ のイコライザーであるとき、正確に $f \colon X \to Y$ のカーネルであることを示します。 $\mathsf{Ab}$ では、$f, g \colon \mathbb{Z}^2 \to \mathbb{Z}$ を $f(x, y) = x + y$ および $g(x, y) = 3x - y$ とします。 $f - g$ のカーネルとして $f$ と $g$ のイコライザーを見つけます。
:::

::: exercise exr:abc-biproduct-z2 {level=1}
$\mathsf{Ab}$では$B = \mathbb{Z}/2 \oplus \mathbb{Z}/2$とします。副産物では、射出が予測を決定することを示します。次に、$i_1(x) = (x, 0)$ と $i_2(x) = (x, x)$ とし、$(B, i_1, i_2, p_1, p_2)$ を $\mathbb{Z}/2$ と $\mathbb{Z}/2$ の副積にする射影 $p_1, p_2 \colon B \to \mathbb{Z}/2$ を見つけます。
:::

::: exercise exr:abc-three-groups {level=1}
各シーケンスがどの位置で正確であるかを決定します。矢印上の各数字 $k$ はマップ $x \mapsto k x$ であり、「mod $3$」は縮小です。

1. $0 \to \mathbb{Z}/2 \xrightarrow{3} \mathbb{Z}/6 \xrightarrow{\text{mod } 3} \mathbb{Z}/3 \to 0$。
2. $0 \to \mathbb{Z}/2 \xrightarrow{2} \mathbb{Z}/4 \xrightarrow{2} \mathbb{Z}/4 \to 0$。
3. $\mathbb{Z}/4 \xrightarrow{2} \mathbb{Z}/4 \xrightarrow{2} \mathbb{Z}/4 \xrightarrow{2} \mathbb{Z}/4$。
:::

::: exercise exr:abc-epi-cancel {level=2}
$\mathcal{C}$ をゼロ オブジェクトを持つ前加法カテゴリとし、$f \colon X \to Y$ とします。 $h f = 0$ を含む各 $h$ が $0$ である場合、および $Y \to 0$ が $f$ のコカーネルである場合に、$f$ が準同型であることを示します。次に、$\mathsf{Grp}$ では、$S_3$ への $\{e, (1\,2)\}$ の包含にはコカーネル $S_3 \to 0$ がありますが、それは準同型 (@thm:cat-epi-grp) ではないことを示します。
:::

::: exercise exr:abc-finite-abelian {level=2}
有限アーベル群がアーベル圏を形成し、それが $\mathsf{Ab}$ に正確に含まれることを示します。次数が固定素数 $p$ のべき乗である有限アーベル群はアーベル圏を形成しますか?有限巡回群は成り立つのでしょうか?
:::

::: exercise exr:abc-grp-not-additive {level=2}
$\mathsf{Grp}$ を前加法カテゴリにする方法がないことを示します。 @thm:abc-biproduct を使用します。前加算カテゴリでは、2 つのオブジェクトの積は余積でもあります。 $\mathbb{Z}/2 \times \mathbb{Z}/2$ と無料製品の $\mathbb{Z}/2 \ast \mathbb{Z}/2$ を比較してください。次に、2 つの準同型射の点ごとの積 $S_3 \to S_3$ が準同型である必要がないことを直接示します。
:::

::: exercise exr:abc-hom-not-right-exact {level=2}
$\operatorname{Hom}(\mathbb{Z}/2, -)$ を短い完全シーケンス $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$ に適用し、結果が @fig:abc-left-exact のように右端を除いて正確であることを示します。次に、$\operatorname{Hom}(-, \mathbb{Z})$ を同じシーケンスに適用し、$\operatorname{Hom}(-, \mathbb{Z})$ も正確ではないことを示します。
:::

::: exercise exr:abc-split-additive {level=2}
$F \colon \mathcal{A} \to \mathcal{B}$ をアーベル圏間の加法関手とする。 $F$ が分割シーケンス $0 \to A \xrightarrow{i_1} A \oplus C \xrightarrow{p_2} C \to 0$ を分割正確シーケンスに送信することを示します。 $F$ は、各分割完全シーケンスを分割完全シーケンスに送信すると推測します。 $- \otimes \mathbb{Z}/2$ が短い正確なシーケンスに送信しないアーベル群の短い正確なシーケンスを与えます。
:::

::: exercise exr:abc-prove-biproduct {level=3}
双対原理を使わずに @thm:abc-biproduct の証明を完了します。副産物 $(A \oplus B, i_1, i_2, p_1, p_2)$ が注射 $i_1$ および $i_2$ との副産物であることを直接示します。次に、@sec:abc-additive という意味での $n$ オブジェクトの副積が、$n$ オブジェクトの積および余積であることを示します。
:::

::: exercise exr:abc-prove-five {level=3}
@thm:abc-five のパート 2 を証明します。$a_2$ と $a_4$ がエピで、$a_5$ がモノラルの場合、$a_3$ はエピです。 $u \in B_3$ から開始して、$B_4$、$A_4$、$A_5$ と追跡し、また戻ってきます。
:::

::: exercise exr:abc-prove-snake {level=3}
@thm:abc-snake の証明を終えます。 $\ker b$ と $\operatorname{coker} b$ で正確さを証明します。次に、$i$ がモノラルの場合、$\ker a \to \ker b$ はモノラルであり、$p'$ がエピの場合、$\operatorname{coker} b \to \operatorname{coker} c$ はエピであることを証明します。
:::

::: exercise exr:abc-prove-adjoint {level=3}
@prop:abc-adjoint-exact の証明を完了します。左随伴 $F$ が正確であることを示します。左随伴がコリミットを維持し、$B \to C$ が $A \to B$ のコーカーネルである場合に $A \to B \to C \to 0$ が正確であることを使用します。
:::

::: exercise exr:abc-prove-coimage {level=3}
$f \colon M \to N$ を $R$ モジュールの準同型とします。 @sec:abc-abelian の意味での $f$ の共像は商マップ $M \to M / \ker f$ であり、そのイメージには $N \to N / f(M)$ のカーネルであるサブモジュール $f(M)$ が含まれていることを示します。 $\bar f$ が最初の同型定理 (@thm:modh-isomorphism-theorems) の同型であることを示します。 @thm:abc-coimage-image から $\mathsf{Mod}_R$ がアーベルであることを推測します。
:::

::: exercise exr:abc-grothendieck {level=4 source=grothendieck1957}
グロタンディークは、無限和に関する公理によってアーベル圏を分類しました。オブジェクトの各ファミリーに余積がある場合、アーベル圏は AB3 を満たします。さらに単型の共積が単型であればAB4を満たす。 AB3 を満たし、短い正確なシーケンスの有向セットにわたるコリミットが正確であれば、AB5 を満たします。公理 AB3\*、AB4\*、AB5\* は双対です。

1. $\mathsf{Ab}$ が AB5 を満たし、したがって AB4 と AB3 も満たすことを示します。
2. $\mathsf{Ab}$ は AB4\* を満たしますが、AB5\* は満たさないことを示します。最後の部分では、短い完全シーケンス $0 \to p^n \mathbb{Z} \to \mathbb{Z} \to \mathbb{Z}/p^n \to 0$ の $n$ に対する制限を取得します。
3. 有限アーベル群の圏が AB3 を満たさないことを示します。
:::

::: exercise exr:abc-mitchell {level=4 source=mitchell1964}
$\mathcal{A}$ をアーベル圏、$S$ をオブジェクトのセットとする。 $S$ を含み、アーベル関数であり、$\mathcal{A}$ のゼロ オブジェクト、副積、カーネル、およびコカーネルを含む、小さな完全なサブカテゴリ $\mathcal{A}_0$ を構築します。各射とオブジェクトの各ペアに対してカーネル、コーカーネル、および副積を選択し、それらを数え切れないほど多くのラウンドで加算し、和集合を求めます。次に、@thm:abc-freyd-mitchell を使用して、$\mathcal{A}$ の @thm:abc-five を証明します。
:::

::: exercise exr:abc-compute {level=2 compute=true}
パッケージ `abelian` のタイプ `Snake` を両方の行 $0 \to \mathbb{Z}/3 \xrightarrow{3} \mathbb{Z}/9 \xrightarrow{\text{mod } 3} \mathbb{Z}/3 \to 0$ で使用します。それぞれの垂直マップを $k$ で乗算すると、$k = 1, \dots, 8$ になります。各 $k$ について、`Sequence` を呼び出して @thm:abc-snake の 6 つのグループの次数を見つけ、$\ker c$ の要素に対して `Delta` を呼び出します。表を手書きで説明し、$k = 3$ に対する $\delta$ を見つけます。
:::

::: exercise exr:abc-lean {level=2 lean=true}
Mathlib では、前加法カテゴリはクラス `Preadditive` であり、`Preadditive.sub_comp` は `(g - h) ≫ f = g ≫ f - h ≫ f` となります。 Mathlib は $f \circ g$ の代わりに `g ≫ f` を書き込みます。 @prop:abc-mono-kernel のパート 2 の一方向を証明します。`g ≫ f = 0` が `g = 0` を暗黙的に示す場合、$f$ はモノラルです。

```lean
import Mathlib.CategoryTheory.Preadditive.Basic
open CategoryTheory

example {C : Type*} [Category C] [Preadditive C] {X Y : C} (f : X ⟶ Y)
    (h : ∀ {Z : C} (g : Z ⟶ X), g ≫ f = 0 → g = 0) : Mono f := by
  sorry
```
:::

::: lean exr:abc-lean
:::

## それについて話してください

- $\mathsf{Ab}$ では 2 つのグループの積と余積は一致しますが、$\mathsf{Grp}$ ではそれらは異なります。 $\mathsf{Ab}$ の構造のどの部分に同意するのかを友人に説明してください。
- アーベル カテゴリには要素がありませんが、@sec:abc-chase のチェイスでは要素が使用されます。埋め込み定理がこれをどのように解決するのか、また要素による証明は矢印による証明よりも厳密ではないのかどうかを議論します。
- 有限階数の自由アーベル群はカーネルとコーカーネルとの加法圏を形成しますが、それはアーベル群ではありません。何が問題なのか、またねじれについてはどうなっているのでしょうか?
- 関手 $\operatorname{Hom}(\mathbb{Z}/2, -)$ は右端で正確性を失います。どのような情報が失われるのか、また派生関手がそれをどのように追跡できるのかを言葉で説明します。
- 小規模プロジェクト: パッケージ `abelian` を使用して、$0 \to \mathbb{Z}/2 \to B \to \mathbb{Z}/4 \to 0$ と $B$ という形式の順序 $8$ のグループであるすべての短い正確なシーケンスをリストし、それらのどれを分割するかを決定します。
