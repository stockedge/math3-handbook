---
title: 演習
---

::: exercise exr:eqv-exponent-two {level=1}
$A$ を、すべての $a \in A$ に対して $a + a = 0$ を持つアーベル群とする。 $A$ が 2 つの要素を持つフィールド $\mathbb{F}_2$ 上のベクトル空間であることを正確に一方向に示します。次に、これらのグループの $\mathsf{Ab}$ の完全なサブカテゴリが $\mathsf{Vect}_{\mathbb{F}_2}$ と同型であることを示します。
:::

::: exercise exr:eqv-two-one {level=1}
$\mathsf{1}$ を 1 つのオブジェクトと 1 つの射を持つカテゴリとし、$\mathsf{2}$ をポーズセット $0 < 1$ とします。関手 $\mathsf{1} \to \mathsf{2}$ と関手 $\mathsf{2} \to \mathsf{1}$ が同等ではないことを示します。したがって、$\mathsf{1}$ と $\mathsf{2}$ は同等ではありません。
:::

::: exercise exr:eqv-preorder-skeleton {level=1}
整数を割り算で並べます: $a$ が $b$ を割るときは $a \le b$。これが予約注文であることを示し、同型オブジェクトのクラスを見つけます。骨格を説明します。スケルトンの最大の要素はどの整数ですか?
:::

::: exercise exr:eqv-initial {level=1}
$\mathrm{Mat}_K$ と $\mathsf{FinVect}_K$ の初期オブジェクトと終端オブジェクトを見つけます。 @prop:eqv-preserves が言うように、@thm:eqv-mat-vect の関手 $M$ が相互に送信していることを確認します。
:::

::: exercise exr:eqv-group-categories {level=1}
$G$ と $H$ をグループとします。 $G \cong H$ のときに $\mathsf{B}G \simeq \mathsf{B}H$ であることを正確に示します。
:::

::: exercise exr:eqv-opposite-equivalence {level=2}
1. 同値 $F \colon \mathcal{C} \to \mathcal{D}$ は、オブジェクトと射に対して同じ作用を持つ同値 $\mathcal{C}^{\mathrm{op}} \to \mathcal{D}^{\mathrm{op}}$ を与えることを示します。
2. ポセット $(\mathbb{Z}, \le)$ がその反対のものと同型であることを示します。
3. ポセット $(\mathbb{N}, \le)$ がその反対のものと等価ではないことを示します。 (@prop:eqv-preservesを使用してください。)
:::

::: exercise exr:eqv-polynomials {level=2}
$K$ をフィールドとし、$n \ge 0$ の場合、$P_n$ を $n$ よりも小さい次数の $K$ 上の多項式の空間とし、$P_0 = \{0\}$ とします。

1. スペース $P_n$ 上の $\mathsf{FinVect}_K$ の完全なサブカテゴリがスケルトンであることを示します。
2. ベース $1, t, \dots, t^{n-1}$ を使用して、このスケルトンと $\mathrm{Mat}_K$ の等価性を記述します。それは圏の同型ですか?
3. 導関数 $P_3 \to P_3$ はどの行列を与えますか?
:::

::: exercise exr:eqv-bijections-skeleton {level=2}
$\mathcal{B}$ を有限集合とそれらの間の全単射のグループイドとします。 $\mathcal{S}$ を、オブジェクト $0, 1, 2, \dots$、$\mathcal{S}(n, n) = S_n$、自明な $S_0$ を含む $\{1, \dots, n\}$ 上の対称群、異なるオブジェクト間の射を持たない圏とする。 $\mathcal{B} \simeq \mathcal{S}$ を表示します。これは@ex:eqv-bijectionsとどのように関係しますか?
:::

::: exercise exr:eqv-pointed {level=2}
尖った集合は選択された要素 $x_0$ を持つ集合 $X$ であり、射 $(X, x_0) \to (Y, y_0)$ は $f(x_0) = y_0$ を持つ写像 $f$ です。部分関数 $X \rightharpoonup Y$ は、サブセット $D \subseteq X$ からの関数 $g \colon D \to Y$ です。 $g$ が $x$ で定義され、$h$ が $g(x)$ で定義される場合、$g \colon X \rightharpoonup Y$ と $h \colon Y \rightharpoonup Z$ の複合は $x$ で定義されます。

1. 集合と部分関数がカテゴリ $\mathsf{Par}$ を形成することを示します。
2. $(X, x_0) \mapsto X \setminus \{x_0\}$ が、指された集合から $\mathsf{Par}$ への関手を与えることを示します。ここで、$f$ は、$f(x) \ne y_0$ を使用して、$f$ の点 $x$ への制限に進みます。
3. この関手は等価であることを示します。それは圏の同型ですか?
:::

::: exercise exr:eqv-character-compute {level=2}
@prop:eqv-finite-abelianの文字を使用してください。

1. $A = \mathbb{Z}/2 \times \mathbb{Z}/4$ の文字を $(1, 0)$ および $(0, 1)$ の値ごとにリストします。 $\widehat{A} \cong A$ を表示します。
2. $i \colon \mathbb{Z}/2 \to \mathbb{Z}/4$ を $x \mapsto 2x$ とします。 $\widehat{i} \colon \widehat{\mathbb{Z}/4} \to \widehat{\mathbb{Z}/2}$を計算します。 $i$ が単射的であり、$\widehat{i}$ が全射的であることを示します。
:::

::: exercise exr:eqv-skeletons-iso {level=3}
1. 2 つの骨格圏間の等価性が圏の同型であることを示します。
2. $\mathcal{S}$ を $\mathcal{C}$ のスケルトン、$\mathcal{T}$ を $\mathcal{D}$ のスケルトンとする。 $\mathcal{S} \cong \mathcal{T}$ のときに $\mathcal{C} \simeq \mathcal{D}$ であることを正確に示します。
:::

::: exercise exr:eqv-unique-inverse {level=3}
$F \colon \mathcal{C} \to \mathcal{D}$ を関数とし、$G$ と $G'$ を両方とも $F$ の逆等価とし、$G$ の場合は $\eta, \varepsilon$、$G'$ の場合は $\eta', \varepsilon'$ という自然同型を持ちます。 $\eta$ と $\varepsilon'$ から構築された自然同型写像によって、$G \cong G'$ を示します。 2 つの異なる選択肢に対する @thm:eqv-criterion の証明の関手 $G$ は自然に同型であると推測します。
:::

::: exercise exr:eqv-boolean-atoms {level=3}
1. $B$ を、$30$ の正の約数のセット ($b \wedge c = \gcd(b, c)$、$b \vee c = \operatorname{lcm}(b, c)$、$b' = 30/b$、$0 = 1$、$1 = 30$) とします。 $B$ がブール代数であることを示します。その原子と $X$ と $B \cong \mathcal{P}(X)$ のセットを見つけます。
2. 有限ブール代数には、いくつかの $n \ge 0$ に対して $2^n$ 要素があることを示します。 $12$ と $\gcd$ および $\operatorname{lcm}$ の約数は、補数のブール代数を形成しないと推定します。
3. @thm:eqv-boolean のもとで、$2$ を $2$ に、$3$ を $15$ に送る、$6$ の約数から $30$ の約数への準同型写像に対応する有限集合のマップはどれですか?
:::

::: exercise exr:eqv-groupoid-connected {level=3}
$\mathcal{G}$ をグループイドとします。同型オブジェクトのクラス $c$ ごとに、その中のオブジェクト $X_c$ を選択し、$G_c$ を $X_c$ の自己同型のグループとする。

1. $\mathcal{G}$ は、クラス $c$ ごとに 1 つのオブジェクトを持ち、$G_c$ の要素である $c$ から $c$ までの射を持ち、異なるオブジェクト間の射は持たない圏と同等であることを示します。
2. 同型グループと一致するクラス間に全単射がある場合、2 つのグループイドが正確に同等であると推定します。
:::

::: exercise exr:eqv-stone {level=4 source=stone1936}
ストーンは、ブール代数がすべての要素が $x^2 = x$ [@stone1936] を満たす環と同じであることを示しました。 $1$ を持つこのようなリングをブール リングと呼びます。

1. それをブールリング $x + x = 0$ および $xy = yx$ で示します。 ($(x + x)^2$ と $(x + y)^2$ を展開します。)
2. ブールリングでは、$x \wedge y = xy$、$x \vee y = x + y + xy$、$x' = 1 + x$ とします。これがブール代数であることを示します。
3. ブール代数では、$x + y = (x \wedge y') \vee (x' \wedge y)$ と $xy = x \wedge y$ とします。これがブールリングであることを示します。
4. 2 つの通路が互いに逆であること、また、写像が $1$ を維持するリングの準同型であるとき、正確にブール代数の準同型であることを示してください。ブール代数の圏はブール環の圏と同型であると推定します。 $\mathcal{P}(X)$の$x + y$とは何ですか?
:::

::: exercise exr:eqv-morita {level=4 source=andersonfuller1992}
$R$ をリング、$n \ge 1$、$S = M_n(R)$ を $R$ 上の $n \times n$ 行列のリングとします。 $(i, j)$ に $1$、他の場所に [@andersonfuller1992] があるマトリックスには $e_{ij}$ と書き込みます。

1. $R$ 上のモジュール $M$ の場合、列 $M^n$ が行列と列の積によって $S$ 上のモジュールを形成することを示します。 $M \mapsto M^n$ が関手 $\mathsf{Mod}_R \to \mathsf{Mod}_S$ であることを示します。
2. $S$ 上のモジュール $N$ の場合、$e_{11} N$ が $R$ 上のモジュールであり、$r$ が行列 $r e_{11}$ として機能することを示します。 $N \mapsto e_{11} N$ が関手 $\mathsf{Mod}_S \to \mathsf{Mod}_R$ であることを示します。
3. $e_{11}(M^n) \cong M$ と $N \cong (e_{11} N)^n$ を $u \mapsto (e_{11} u, e_{12} u, \dots, e_{1n} u)$ で自然に表示します。 $\mathsf{Mod}_R \simeq \mathsf{Mod}_S$ であると推測します。
4. $R = K$ をフィールドとし、$n = 2$ とします。リング $K$ と $M_2(K)$ は、モジュールのカテゴリは同等ですが、同型ではないことを示します。
:::

::: exercise exr:eqv-finset-count {level=2 compute=true}
パッケージ `equiv` の関数 `FinSets(k)` は、$\{0, \dots, n - 1\}$ と $n \le k$ のセットに $\mathsf{FinSet}$ の完全なサブカテゴリを構築します。

1. `FinSets(4)` が $499$ 射を持つことを手で示します。
2. そのうち同型写像はいくつありますか?
3. `FinSets(4)` で `Classes` および `Skeleton` を実行します。 $5$ クラスが存在し、スケルトンに $499$ 射があることを確認してください。なぜ？
:::

::: exercise exr:eqv-lean-faithful {level=2 lean=true}
Mathlib では、関手 `F : C ⥤ D` は、インスタンス `F.Faithful` を持つ場合に忠実であり、その場合、`F.map_injective` は、`F.map` が各ホーム集合で単射的であると言います。 `F` と `G` の合成は `F ⋙ G` です。 2 つの忠実な関手の合成が忠実であることを証明します。

```lean
import Mathlib.CategoryTheory.Equivalence
open CategoryTheory

example {C D E : Type*} [Category C] [Category D] [Category E] (F : C ⥤ D) (G : D ⥤ E)
    [F.Faithful] [G.Faithful] : (F ⋙ G).Faithful where
  map_injective := sorry
```

Mathlib ではこれは `Functor.Faithful.comp` です。その構造体 `Equivalence` は `C ≌ D` と書かれ、関手と自然同型写像 `unitIso` および `counitIso` を保持します。
:::

::: lean exr:eqv-lean-faithful
:::

## それについて話してください

- 線形代数を知っている友人に、「行列は線形写像と同じである」が真である理由と偽である理由を説明してください。どちらの半分が @prop:eqv-mat-not-iso で、どちらの半分が @thm:eqv-mat-vect ですか?
- 等価性の定義では、$G \circ F = 1$ ではなく、$G \circ F \cong 1$ が必要です。 $\mathsf{FinSet}$ とそのスケルトンを例として、関手の方程式が強すぎる理由を説明します。
- スケルトンには各種類のオブジェクトが 1 つずつあり、同型に至るまで固有です。なぜ数学者は依然として $\mathrm{Mat}_K$ よりも $\mathsf{FinVect}_K$ を、そのスケルトンよりは $\mathsf{FinSet}$ を好むのでしょうか?
- 「空間はその上の機能によって知られる」という主張について議論してください。 @sec:eqv-duality の二重性のうちどれがそれをサポートしていますか?
- 小規模プロジェクト: `equiv` パッケージを使用して、最大 4 つの要素とその全単射を含む有限集合のグループイドを構築します。そのスケルトンを計算し、自己同型群を @exr:eqv-groupoid-connected と比較します。
