---
title: 演習
---

::: exercise exr:yon-abelian {level=1}
忘却関手 $\mathsf{Ab} \to \mathsf{Set}$ がユニバーサル要素 $1 \in \mathbb{Z}$ を持つ $\mathbb{Z}$ で表されることを示します。 $(\mathbb{Z}, -1)$も普遍的な要素なのでしょうか？
:::

::: exercise exr:yon-products-of-sets {level=1}
$\mathsf{Set}$ の恒等関手は 1 つの要素の集合で表され、関手 $X \mapsto X \times X$、$f \mapsto f \times f$ は 2 つの要素の集合で表されることを示します。それぞれの普遍的な要素を与えてください。
:::

::: exercise exr:yon-empty-presheaf {level=1}
$E$ を、すべてのセット $X$ の $E(X) = \varnothing$ を持つ $\mathsf{Set}$ のプリシーフとします。 $E$ は表現可能ですか?すべての $X$ の $F(X) = \{0\}$ を備えた $\mathsf{Set}$ のプレシーフはどうなりますか?
:::

::: exercise exr:yon-down-set-representable {level=1}
$P$ をポーズセットとし、$D$ を $P$ のダウンセットとし、それ以外の場合は $x \in D$ の場合は $D(x) = \{\ast\}$、それ以外の場合は $D(x) = \varnothing$ を持つプレシーフとしてします。 $D$ が最大の要素を持つとき、$D$ は正確に表現可能であり、その要素 $x$ に対しては $\mathord{\downarrow} x$ であることを示します。
:::

::: exercise exr:yon-power-units {level=2}
$U \colon \mathsf{CRing} \to \mathsf{Set}$ がそのユニットのグループにリングを送信できるようにします。 @prop:yon-ring-units と米田補題を使用して、すべての自然変換 $U \Rightarrow U$ を求めます。各環の群の準同型写像はどれですか?
:::

::: exercise exr:yon-idempotents {level=2}
リングの要素 $e$ は、$e^2 = e$ (A4、@def:rng-idempotent) のときに冪等です。 $R$ をべき等のセットに送信する関手 $\mathsf{CRing} \to \mathsf{Set}$ が $\mathbb{Z}[x]/(x^2 - x)$ で表されることを示します。このリングが $\mathbb{Z} \times \mathbb{Z}$ と同型であることを示します。
:::

::: exercise exr:yon-equivalence-relations {level=2}
集合 $X$ の場合、$Q(X)$ を $X$ 上の同値関係の集合とする。 $X$ 上のマップ $f \colon Y \to X$ および $\sim$ の場合、$f(y) \sim f(y')$ の場合、$Q(f)(\sim)$ を $Y$ 上の $y \approx y'$ との関係とします。

1. $Q$ が $\mathsf{Set}$ のプリシーフであることを示します。
2. $Q$ が表現できないことを示します。 ($Q(\{0\})$ と $Q(\{0, 1\})$ をホムセットと比較してください。)
:::

::: exercise exr:yon-down-set-meets {level=2}
$P$ をポーズセットとし、$x$ を $\mathord{\downarrow} x$ に送信します。

1. $x$ と $y$ の最大下限が $x \wedge y$ である場合は、$\mathord{\downarrow} (x \wedge y) = \mathord{\downarrow} x \cap \mathord{\downarrow} y$ であることを示します。
2. $12$ の約数で、$\mathord{\downarrow} 4 \cup \mathord{\downarrow} 6$ と $\mathord{\downarrow} 12$ を比較します。したがって、マップは最小上限を共用体に送信しません。
:::

::: exercise exr:yon-closed-sets {level=2}
$C$ を、空間をその閉集合のセットに送信する $\mathsf{Top}$ のプレシーフとし、連続マップ $f$ を $Z \mapsto f^{-1}(Z)$ にします。 $C$ がシェルピンスキー空間 $S$ で表現されることを示し、普遍要素を与えます。 $C$ が開集合のプレシーフと同型であることを示し、自然な同型を見つけます。
:::

::: exercise exr:yon-covariant-power-set {level=2}
$\mathcal{P}_\ast \colon \mathsf{Set} \to \mathsf{Set}$ が $X$ をそのサブセットのセットに送信し、$f$ を $S \mapsto f(S)$ に送信します。 $\mathcal{P}_\ast$ が関手であり、表現できないことを示します。 (最初に $\mathcal{P}_\ast(\varnothing)$ を見てください。)
:::

::: exercise exr:yon-covariant-direct {level=3}
米田補題の共変形式 (@cor:yon-covariant) を、反対の圏を使用せずに直接証明します。関手 $G \colon \mathcal{C} \to \mathsf{Set}$ とオブジェクト $X$ について、$\alpha \mapsto \alpha_X(1_X)$ が自然変換 $\operatorname{Hom}(X, -) \Rightarrow G$ から $G(X)$ への全単射であることを示し、その逆を与えます。
:::

::: exercise exr:yon-truth-values {level=3}
$P$ をポセットとします。

1. 各セット $F(x)$ に最大 1 つの要素を持つ $P$ 上のプレシーフが、自然同型までのダウンセットであることを示します。
2. このような 2 つのプレシーブ間には自然変換が最大 1 つ存在すること、および最初のダウンセットが 2 番目のダウンセットに含まれる場合に 1 つだけ存在することを示します。
3. @thm:yon-embedding から @prop:yon-down-sets を推定します。
:::

::: exercise exr:yon-frac-direct {level=3}
$R$ を整数領域とします。体 $K$ と単射準同型 $\iota \colon R \to K$ が A4、@thm:idom-universal のプロパティを持つとします。体への各単射 $\varphi \colon R \to L$ は、ちょうど 1 つの $\Phi \colon K \to L$ に対して $\Phi \circ \iota$ になります。米田補題を使用しない場合、$\iota(a)$ を $a/1$ に送信する 1 つの同型写像によって $K \cong \operatorname{Frac} R$ を示します。あなたの証明と @thm:yon-unique の証明を比較してください。
:::

::: exercise exr:yon-abelian-elements {level=3}
$U \colon \mathsf{Ab} \to \mathsf{Set}$ を忘却関手とします。

1. カテゴリ $\operatorname{el}(U)$: そのオブジェクト、その射、およびその構成について説明します。
2. $\operatorname{el}(U)$ のすべての初期オブジェクトと、それらの間の同型写像を見つけます。
3. $\operatorname{el}(U)$ のすべての端末オブジェクトを検索します。
:::

::: exercise exr:yon-ext {level=4 source=yoneda1954}
$p$ を素数とする。 $\mathbb{Z}/p$ の $\mathbb{Z}/p$ による拡張は、単射準同型 $i \colon \mathbb{Z}/p \to E$ と全射準同型 $\operatorname{im} i = \ker q$ を持つアーベル群 $E$ です。同型 $E \to E'$ が $i$ および $q$ を尊重する場合、2 つの拡張は等価です。

1. $E$ には $p^2$ 要素があるため、$\mathbb{Z}/p^2$ または $\mathbb{Z}/p \times \mathbb{Z}/p$ であることを示します。
2. 拡張子のクラスが正確に $p$ 存在することを示します。1 つは $E = \mathbb{Z}/p \times \mathbb{Z}/p$、$p - 1$ は $E = \mathbb{Z}/p^2$ です。

米田はそのようなクラスを分割拡張をゼロとしてグループ化した。射影モジュールを使用しない $\operatorname{Ext}^1(\mathbb{Z}/p, \mathbb{Z}/p) \cong \mathbb{Z}/p$ の説明です。
:::

::: exercise exr:yon-enriched {level=4 source=kelly1982}
$A$ を体 $K$ 上の代数とし、$\mathsf{B}A$ を 1 つのオブジェクト $\ast$ と射としての $A$ の要素を持つ圏とします。 $\mathsf{B}A$ 上の $K$ 線形プレシーフは、$F(\ast)$ がベクトル空間、各 $F(a)$ が線形マップ、および $a \mapsto F(a)$ が線形であるプレシーフ $F$ です。

1. $\mathsf{B}A$ 上の $K$ 線形プリシーフが正しい $A$ モジュール $M$ であり、$\operatorname{Hom}(-, \ast)$ が正しい乗算によってそれ自体に作用する $A$ であることを示します。
2. 加群準同型 $A \to M$ がベクトル空間を形成し、$\varphi \mapsto \varphi(1)$ が $M$ に対する線形同型であることを示します。これは、$K$ 線形圏の米田補題です。
3. 右 $A$ 加群の準同型 $A \to A$ が $A$ と同型の代数を形成すると推論します。
:::

::: exercise exr:yon-graph-compute {level=2 compute=true}
$F$ を、並列ペアのプレシーフとして、頂点 $0$ および $1$ と 3 つの辺 $0 \to 1$、$1 \to 0$、および $1 \to 1$ を持つグラフとする。これはテスト `TestGraph` のプレシーフです。

1. 米田の補題により、自然変換 $\operatorname{Hom}(-, 0) \Rightarrow F$ と $\operatorname{Hom}(-, 1) \Rightarrow F$ はいくつありますか? `Nats` を実行して比較します。
2. すべての自然な変換 $F \Rightarrow F$、グラフ自体へのマップを手動で見つけます。 `Nats(F, F)` が $2$ を検出することを確認します。
3. $\operatorname{el}(F)$ の物体と射を手作業で数えて、`Elements` と比較します。 `Terminal` が端末オブジェクトを見つけるように $F$ を変更します。
:::

::: exercise exr:yon-lean-iso {level=2 lean=true}
Mathlib では米田埋め込みは `yoneda : C ⥤ Cᵒᵖ ⥤ Type v` であり、`Yoneda.fullyFaithful` は完全に忠実であると言っています。 `F` が完全に忠実であるという `hF : F.FullyFaithful` の証明には `hF.preimageIso` があり、これにより同型 `F.obj X ≅ F.obj Y` が同型 `X ≅ Y` に変わります。 @cor:yon-iso を証明します。

```lean
import Mathlib.CategoryTheory.Yoneda
open CategoryTheory

example {C : Type*} [Category C] (X Y : C) (e : yoneda.obj X ≅ yoneda.obj Y) : X ≅ Y :=
  sorry
```

@thm:yon-lemma の全単射は `yonedaEquiv` であり、プレシーフ `F` を `X` で表現したものは構造 `F.RepresentableBy X` です。
:::

::: lean exr:yon-lean-iso
:::

## それについて話してください

- 群に詳しい友人に、「群はそれ自体に対する作用によって知られる」と「物体はその物体への射によって知られる」が同じ命題である理由を説明してください。
- 以前の巻では、自由群、多項式環、およびテンソル積が、それぞれ独自の方法で同型写像に至るまで一意であることが証明されました。 @thm:yon-unique がこれらの証明に何を追加するのか、また何が証明されないのかについて議論します。オブジェクトが存在することは示されません。
- 米田補題はオブジェクトを関手で置き換えますが、これははるかに大きなものです。なぜこれは損失ではなく利益なのでしょうか?例として、$12$ の約数のポセットとそのダウンセットを使用します。
- 「普遍的なプロパティは端末オブジェクトである」という主張について議論します。 @ex:yon-universal の例のうち、どれが終端オブジェクトでどれが初期オブジェクトで、どのカテゴリに属しますか?
- 小規模プロジェクト: `yoneda` パッケージを使用して、最大 2 つの頂点と 2 つのエッジを持つ平行ペア上のすべてのプレシーブを同型まで検索し、それらのうちどれが表現可能であるかをリストします。
