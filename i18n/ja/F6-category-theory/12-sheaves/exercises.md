---
title: 演習
---

::: exercise exr:shv-continuous-presheaf {level=1}
連続関数が、リング準同型を制限マップとして使用して、$\mathbb{R}$ 上にリング $C$ のプレシーフを形成することを示します。制約 $C(\mathbb{R}) \to C((0, 1))$ が単射的でも上でもないことを示します。
:::

::: exercise exr:shv-two-components {level=1}
$X = (0, 1) \cup (2, 3)$ と $P$ を、値 $\{0, 1\}$ を持つ $X$ 上の定数プレシーフとします。 $X$ の 2 つの間隔ごとのカバーについて、互換性のあるファミリーと $P(X)$ の要素を数えます。 $P^{\#}(X)$ には要素がいくつありますか?
:::

::: exercise exr:shv-constant-stalks {level=1}
定数層 $\underline{A}$ の各ストークが $A$ であること、および 2 つのローカル定数関数が $x$ で同じ値を取る場合、正確に $x$ で同じジャームを持つことを示します。
:::

::: exercise exr:shv-section-restriction {level=1}
$E \subseteq X$ を部分空間とし、$p \colon E \to X$ をその包含とする。 $U \subseteq E$ の場合は $\Gamma(U, p)$ が点であり、それ以外の場合は空であることを示し、制限マップを与えます。 $x$ が $E$ の内部点である場合、$x$ のストークは点であり、それ以外の場合は空であることを示します。
:::

::: exercise exr:shv-indiscrete {level=2}
$X$ には、オープン セット $\varnothing$ および $X$ のみを含むトポロジを実行させます。 $F \mapsto F(X)$ が $\mathsf{Sh}(X)$ から $\mathsf{Set}$ までの等価であることを示し、束の茎を計算します。
:::

::: exercise exr:shv-sierpinski-morphisms {level=2}
@prop:shv-sierpinskiを証明してください。シェルピンスキー空間上の層の射が可換平方であることを示し、集合が $1$ または $2$ 要素を持つ $S$ 上の $8$ 層を手で数えます。
:::

::: exercise exr:shv-locally-bounded {level=2}
$B'(U)$ を、連続かどうかに関係なく、すべての有界関数 $U \to \mathbb{R}$ のセットとします。各点の周りの開集合上で境界付けられた局所有界関数が層を形成し、それが $B'$ の層化であることを示します。 $B'((0, 1))$ にない $(0, 1)$ 上のセクションを指定します。
:::

::: exercise exr:shv-skyscraper-image {level=2}
$i \colon \{x\} \to X$を点の包含とする。 $i_\ast A \cong x_\ast A$ を表示します。スパン空間上の開いた部分集合のプレシーフ $O$ と $|A| = 2$ について、射 $O \to a_\ast A$ を @thm:shv-image-adjunction で数えます。
:::

::: exercise exr:shv-germ-units {level=2}
$\mathbb{R}$ 上の連続関数の束のストーク $C_x$ はリングです。 $f$ の胚芽が $f(x) \ne 0$ のときの単位であることを示してください。 $f(x) = 0$ を持つ細菌が $C_x$ の唯一の最大理想を形成すると推測します。
:::

::: exercise exr:shv-equalizer-ab {level=3}
$F$ をアーベル群の前層とする。各開集合 $U$ の各カバーについて、@eq:shv-equalizer のマップ $e$ および $p - q$ を使用して、シーケンス $0 \to F(U) \to \prod F(U_i) \to \prod F(U_i \cap U_j)$ が正確であるとき、$F$ が束であることを示します。
:::

::: exercise exr:shv-separated {level=3}
各マップ $\eta_U \colon F(U) \to F^{\#}(U)$ が単射である場合、プレシーフ $F$ が @def:shv-sheaf の局所性条件を正確に満たすことを示します。
:::

::: exercise exr:shv-double-cover {level=3}
$\mathbb{C}$における単位円の写像$z \mapsto z^2$を$p \colon S^1 \to S^1$とする。 $p$ が局所同型写像であり、そのセクションの束には各開弧 $A \ne S^1$ 上に $2$ 要素があり、$S^1$ 上には要素がないことを示します。それは局所的に一定であり、一定ではないと推定します。
:::

::: exercise exr:shv-polynomial {level=3}
$\mathrm{Pol}(U)$ を、多項式の制限である開集合 $U \subseteq \mathbb{R}$ 上の関数の集合とする。 $\mathrm{Pol}$ が局所性を満たす事前層であり、その層化が各点付近の多項式関数の層であることを示します。 2 つの間隔はそれぞれの間隔で一致し、$(0, 1) \cup (2, 3)$ では異なることを示します。
:::

::: exercise exr:shv-images-compose {level=3}
$f \colon X \to Y$ と $g \colon Y \to Z$ を連続とする。 $(g \circ f)_\ast = g_\ast \circ f_\ast$ と $(g \circ f)^{-1} \cong f^{-1} \circ g^{-1}$ を証明してください。開集合 $U$ の包含 $j$ については、$j^{-1} j_\ast F \cong F$ を示します。
:::

::: exercise exr:shv-leray {level=4 source=leray1946}
Leray の最初のシーブは、空間の閉じた集合にモジュールを割り当てました。閉集合 $K \subseteq \mathbb{R}$ の場合、有界ギャップの線形補間によって、$K$ 上の各連続関数が $\mathbb{R}$ まで拡張されることを示します。 $\operatorname{colim}_{U \supseteq K} C(U)$ から $C(K)$ へのマップがオンになっていること、およびそれが $K = \{0\}$ に対して単射的ではないことを示します。
:::

::: exercise exr:shv-godement {level=4 source=godement1958}
Godement の本では、@prop:shv-exponential での接着の失敗を測定する層コホモロジーを構築しています。 $Q$ を $\exp$ のプレシーフ コーカーネルとします。開いているディスク $D \subseteq \mathbb{C} \setminus \{0\}$ ごとに $Q(D) = 0$ を表示します。 $g \in C(X, \mathbb{C}^\times)$ の場合、$t \mapsto g(e^{it})$ を $\exp$ に沿って $[0, 2 \pi]$ 上の連続 $L$ にリフトし、$g \mapsto (L(2 \pi) - L(0)) / (2 \pi i)$ が同型 $Q(X) \cong \mathbb{Z}$ を与えることを示します。
:::

::: exercise exr:shv-compute {level=2 compute=true}
パッケージ `sheaf` を使用して、セットが $1$ または $2$ 要素を持つスパン空間上のプレシーブをリストし、$904$ の $26$ がシーブであることを確認します。 $26$という数字を@ex:shv-spanで説明してください。 $36$ プレシーブと $8$ シーブを使用するシェルピンスキー空間、および選択した $3$ ポイント上のトポロジに対して、この手順を繰り返します。
:::

::: exercise exr:shv-lean {level=2 lean=true}
Mathlib では、空間 `X` 上の型の束は `TopCat.Sheaf (Type) X` であり、`Opens.leSupr U i` は `U i` を共用体に含めたものです。 @def:shv-sheaf の局所性条件を `TopCat.Sheaf.eq_of_locally_eq` で証明します。

```lean
import Mathlib.Topology.Sheaves.SheafCondition.UniqueGluing
open CategoryTheory TopologicalSpace Opposite

example {X : TopCat.{0}} (F : TopCat.Sheaf (Type 0) X) {ι : Type} (U : ι → Opens X)
    (s t : F.1.obj (op (iSup U)))
    (h : ∀ i, F.1.map (Opens.leSupr U i).op s = F.1.map (Opens.leSupr U i).op t) :
    s = t := by
  sorry
```
:::

::: lean exr:shv-lean
:::

## それについて話してください

- 連続性、微分可能性、局所的恒常性は局所的ですが、有界性は局所的ではありません。関数に関する別の条件を見つけて、それが束を与えるかどうかを決定します。
- 束は関手、$X$ 上の空間、およびセクションで接着された茎のファミリーです。 3 つのビューのうち、各章の証明が簡単になったのはどれですか?
- 小さなプロジェクト: `sheaf` パッケージを使用して、$3$ ポイント上の $29$ トポロジでランダムなプレシーブのシェイフ化を計算し、各ユニット マップ $\eta \colon P \to P^{\#}$ がストーク上の全単射であることを確認します。
