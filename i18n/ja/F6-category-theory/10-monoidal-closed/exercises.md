---
title: 演習
---

::: exercise exr:mcc-set-sum {level=1}
$(\mathsf{Set}, +, \varnothing)$ がモノイダル圏 ($A + B = (\{0\} \times A) \cup (\{1\} \times B)$) であることを示します。要素にアソシエーターとユニターを記述し、$(A + \varnothing) + B$ の要素の三角形を確認します。
:::

::: exercise exr:mcc-set-monoid {level=1}
$M = \{0, 1, 2\}$ では、$\mu(a, b) = \max(a, b)$ と $\eta(\ast) = 0$ とします。 $(\mathsf{Set}, \times, 1)$ の @def:mcc-monoid-object の 3 つの方程式を要素上で確認します。次に、$\mu(a, b) = \min(a, b)$ と $\eta(\ast) = 0$ がそのうちの 1 つで失敗することを示します。
:::

::: exercise exr:mcc-set-hom {level=1}
デカルト閉カテゴリ $\mathsf{Set}$ では、$B^1 \cong B$、$1^A \cong 1$、および $B^{\varnothing} \cong 1$ を示します。 $|A| = 2$ と $|B| = 3$ の場合、$B^A$ には要素がいくつありますか? $g(0) = 2$ および $g(1) = 0$ を含むマップ $g$ の $\operatorname{ev}(g, 1)$ を検索します。
:::

::: exercise exr:mcc-discrete {level=1}
$(M, \cdot, e)$ をモノイドとします。 $M$ と $m \otimes n = m \cdot n$ および $I = e$ の離散圏が厳密なモノイダル圏であることを示します。 $M$ が可換であるときにその上の編組が正確に存在し、その場合には一意であることを示します。
:::

::: exercise exr:mcc-set-pentagon {level=2}
$(\mathsf{Set}, \times, 1)$ では、$\alpha$ をマップ $((a, b), c) \mapsto (a, (b, c))$ とします。 $\alpha$ が自然であり、それが $(- \times -) \times -$ から $- \times (- \times -)$ への唯一の自然な変換であることを証明します。ヒント: 1 つの要素を含む 3 つのセットでコンポーネントを見つけ、1 つの要素を含むセットのマップを使用します。同様に五角形を導き出します。
:::

::: exercise exr:mcc-matrix-algebra {level=2}
$M_2(K)$ を、行列単位 $E_{ij}$ の基礎を持つ $2 \times 2$ 行列の空間とする。 $E_{ij} \otimes E_{kl}$ に基づく行列乗算の線形マップ $\mu \colon M_2(K) \otimes M_2(K) \to M_2(K)$ とマップ $\eta \colon K \to M_2(K)$ を求めます。 @def:mcc-monoid-objectの単位則を基に確認してください。
:::

::: exercise exr:mcc-cat-ccc {level=2}
$\mathsf{Cat}$ が $\mathcal{B}^{\mathcal{A}} = [\mathcal{A}, \mathcal{B}]$ を使用して閉デカルトであることを示します。オブジェクトと射に対して $\operatorname{ev} \colon [\mathcal{A}, \mathcal{B}] \times \mathcal{A} \to \mathcal{B}$ を定義し、交換則 (@thm:fnt-interchange) により関手であることを確認します。関手 $F \colon \mathcal{X} \times \mathcal{A} \to \mathcal{B}$ の場合、$\hat{F}$ を定義します。
:::

::: exercise exr:mcc-sign-unique {level=2}
$c$ を $K$ の非ゼロ要素とする。段階的ベクトル空間では、同次の $v$ および $w$ を $\sigma_{V, W}(v \otimes w) = c^{|v| |w|} \, w \otimes v$ とします。 $\sigma$ が自然同型であること、および $c^2 = 1$ のときに六角形が正確に成り立つことを示します。ヒント: 度は $2$ を法として加算します。
:::

::: exercise exr:mcc-zero-initial {level=2}
$\mathcal{C}$ を、初期オブジェクト $0$ を持つデカルト閉カテゴリとする。 @eq:mcc-closed から、$0 \times X$ が各 $X$ の初期値であることを直接証明します。各射 $f \colon X \to 0$ は同型であると推定します。
:::

::: exercise exr:mcc-prove-vect-closed {level=3}
基底のある有限次元空間の @thm:mcc-vect-closed を証明します。 $\dim U = m$、$\dim V = n$、$\dim W = p$とします。 $h \colon U \otimes V \to W$ の行列が $p \times m n$ 行列であること、$\varphi(h) \colon U \to \operatorname{Hom}(V, W)$ の行列が $p n \times m$ 行列であること、および $\varphi$ が一方のエントリを他方に移動することを示します。
:::

::: exercise exr:mcc-prove-set-ccc {level=3}
@def:mcc-cartesian-closed から @thm:mcc-set-ccc を証明します。 $f \colon X \times A \to B$ については、$\hat{f}(x)(a) = f(x, a)$ が @eq:mcc-transpose を満たすこと、およびそれが満たす唯一のマップであることを示します。
:::

::: exercise exr:mcc-prove-presheaf {level=3}
@thm:mcc-presheaf-ccc の証明を完了してください。 $G^F$ がプレシーフであること、$\operatorname{ev}$ が自然であること、$\hat{h}$ と $\check{g}$ が自然な変換であること、およびそれらが互いに逆であることを示します。次に、$\mathcal{C}$ が恒等ではない 1 つの射を含む圏 $0 \to 1$ である場合の $G^F$ を見つけます。
:::

::: exercise exr:mcc-prove-monads {level=3}
$([\mathcal{C}, \mathcal{C}], \circ, 1_{\mathcal{C}})$ におけるモノイド オブジェクト $\theta \colon (T, \mu, \eta) \to (T', \mu', \eta')$ の射が、$\theta_X \circ \mu_X = \mu'_X \circ T'(\theta_X) \circ \theta_{T(X)}$ と $\theta_X \circ \eta_X = \eta'_X$ による自然変換であることを示します。モノイド $M$ および $N$ について、各準同型射 $M \to N$ が $M \times -$ から $N \times -$ までの射を与えることを示します。
:::

::: exercise exr:mcc-prove-distributive {level=3}
米田補題を使って @prop:mcc-distributive を証明します。 $X$ で自然な全単射を検索します。
$$ \mathcal{C}((A + B) \times C, X) \cong \mathcal{C}(A \times C, X) \times \mathcal{C}(B \times C, X) \cong \mathcal{C}((A \times C) + (B \times C), X) , $$
そして、それらの合成がステートメントの射に由来することを確認します。
:::

::: exercise exr:mcc-coherence {level=4 source=maclane1963natural}
$I$ のない単語について、@thm:mcc-coherence の最初の部分を証明します。単語から右括弧で囲まれた単語までの $\alpha$ によるステップの 2 つのパスが同じ射を与えることを示します。各ステップが下げる単語のメジャーに対して帰納法を使用します。ステップを重ねる場合は五角形を使用します。
:::

::: exercise exr:mcc-lambek-scott {level=4 source=lambek1986}
$\mathcal{T}$ を、そのオブジェクトが @sec:mcc-lambda の型であり、その射が $A \to B$ である、方程式までの項 $x : A \vdash t : B$ であるカテゴリとする。 $\mathcal{T}$ が $B^A = A \to B$ とともに閉デカルトであることを示します。次に、デカルト閉圏 $\mathcal{C}$ の解釈 $[-]$ が、構造を保持し、基本型で選択された値を取る唯一の関手 $\mathcal{T} \to \mathcal{C}$ であることを示します。
:::

::: exercise exr:mcc-compute {level=2 compute=true}
パッケージ `monoidal` を使用すると、小さな有理エントリと最大 $3 \times 3$ のサイズを持つランダム行列 $a$、$b$、および $c$ を取得できます。 $\alpha \circ ((a \otimes b) \otimes c) = (a \otimes (b \otimes c)) \circ \alpha$ と `Kron`、`Mul`、および `Assoc` の自然性、`Natural` とのスワップの自然性、ランダム グレードの次元の五角形と六角形を確認してください。次に、`Curry` を使用して、最大 $3$ 要素を持つすべてのセットの $|Z^{X \times Y}| = |(Z^Y)^X|$ をチェックします。
:::

::: exercise exr:mcc-lean {level=2 lean=true}
Mathlib では、モノイド閉圏には内部ホム `ihom A`、`tensorLeft A` の右随伴、関手 $A \otimes -$ があり、`ihom.adjunction A` は加法です。この形式で @eq:mcc-closed の全単射を証明してください。

```lean
import Mathlib.CategoryTheory.Monoidal.Closed.Basic
open CategoryTheory MonoidalCategory

example {C : Type*} [Category C] [MonoidalCategory C] [MonoidalClosed C] (A X Y : C) :
    (A ⊗ X ⟶ Y) ≃ (X ⟶ (ihom A).obj Y) := by
  sorry
```
:::

::: lean exr:mcc-lean
:::

## それについて話してください

- $\mathsf{Set}$ のアソシエーターは「明白」ですが、定義ではそれをデータとして要求します。本で $(A \times B) \times C$ と $A \times (B \times C)$ がセットとして特定されている場合に何が問題になるかを話し合います。
- 「モナドはエンド関手の範疇におけるモノイドである」というフレーズは有名なジョークです。モノイドとリストモナドを知っている友人にそれを説明し、それぞれの単語が何を意味するかを言ってください。
- 小さなプロジェクト: パッケージ `monoidal` を使用して、符号ルールの $V \otimes V \otimes V$ 上の編組の製品として 3 つのストランドの編組 $s_1 s_2 s_1$ を構築し、それを $s_2 s_1 s_2$ と比較します。
