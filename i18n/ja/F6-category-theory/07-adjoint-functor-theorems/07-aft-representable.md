---
title: 代表可能な関手
---

関手 $H \colon \mathcal{C} \to \mathsf{Set}$ は、オブジェクト $A$ (@def:yon-representable) の $H \cong \mathcal{C}(A, -)$ のときに表現可能です。第 4 章では、要素のカテゴリ $\operatorname{el}(H)$ に初期オブジェクト (@thm:yon-elements) があるときにこれが正確に発生することを示しました。 @thm:aft-initial では、@thm:aft-general と同じ形式で表現可能性のテストが行​​われます。

::: theorem thm:aft-representable (Representability theorem) {lean="none: this library has only one direction, not the converse that gives a representable functor"}
$\mathcal{C}$ を完全なカテゴリとし、$H \colon \mathcal{C} \to \mathsf{Set}$ を関子とします。次に、$H$ が制限を保持し、次のプロパティを持つ $(A_i, x_i)$、$i \in I$、および $x_i \in H(A_i)$ のペアのセットが存在する場合、$H$ は正確に表現可能です。各オブジェクト $Y$ および各 $y \in H(Y)$ には、$i \in I$ および $h \colon A_i \to Y$ と $H(h)(x_i) = y$ があります。
:::

::: proof
$H \cong \mathcal{C}(A, -)$ の場合、$H$ は @thm:lim-hom-preserves による制限を維持します。ユニバーサル要素 $x \in H(A)$ は、@def:yon-universal-element による必須プロパティを備えたセット $\{(A, x)\}$ を提供します。

逆に$\mathbf{1} = \{\ast\}$とします。要素 $y \in H(Y)$ はマップ $\mathbf{1} \to H(Y)$ であるため、$\operatorname{el}(H)$ はカンマ カテゴリ $(\mathbf{1} \downarrow H)$ です。 $H$ は制限を維持するため、このカテゴリは @lem:aft-comma-complete によって完了します。 $(A_i, x_i)$ のペアは、その弱い初期セットを形成します。 @thm:aft-initial により、$\operatorname{el}(H)$ は初期オブジェクトを持ち、@thm:yon-elements により、これは $H$ のユニバーサル要素になります。したがって、$H$ は表現可能です。
:::

この定理は単一オブジェクト $\mathbf{1}$ での解セットを使用します。ここで、@thm:aft-general は各セット $X$ で 1 つ必要になります。 4 つの例が続きます。最初の 3 つでは、表現するオブジェクトは手動で構築できますが、定理は構築しなくても存在することを証明します。 4 番目の関手は表現できません。

1. $H \colon \mathsf{Grp} \to \mathsf{Set}$ が $G$ を $(a, b) \in G \times G$ と $a^2 = b^3$ のペアのセットに送信します。グループの積とイコライザーは基礎となるセット (@prop:lim-grp-creates) に基づいて計算され、関係 $a^2 = b^3$ は、各因子またはグループ全体で成立する場合と正確に積またはサブグループで成立します。したがって、$H$ は積とイコライザーを保持し、すべての制限を保持します。 $G$ のペア $(a, b)$ は、@prop:aft-size-bound による可算サブグループ $\langle a, b \rangle$ にあります。したがって、$\mathbb{N}$ のサブセット上のグループである $(K, (a, b))$ と $K$ のペアは定理の集合を与えます。代表オブジェクトは、ジェネレーターとリレーションによって与えられるグループ $\langle a, b \mid a^2 = b^3 \rangle$ です (A3、第 11 章)。
2. $H \colon \mathsf{CRing} \to \mathsf{Set}$ が可換リングをユニットのセット $R^{\times}$ に送信します。製品のユニットはユニットのファミリーです。 $u$ が $f, g \colon R \to R'$ のイコライザー内にある $R$ のユニットである場合、$f(u^{-1}) = f(u)^{-1} = g(u)^{-1} = g(u^{-1})$ であるため、$u^{-1}$ も同様です。したがって、$H$ は制限を維持します。ユニット $u$ は、$u$ と $u^{-1}$ によって生成された可算部分環内にあります。定理は代表オブジェクトを与え、@prop:yon-ring-units はそれが $\mathbb{Z}[x, x^{-1}]$ であることを示します。
3. $R$ を可換リングとし、$M$ と $N$ を $R$ モジュールとします。 $H \colon \mathsf{Mod}_R \to \mathsf{Set}$ が $L$ を [[bilinear-map|bilinearmaps]] $M \times N \to L$ のセットに送信させます。積の各座標とサブモジュールのモジュール全体で双線形性がチェックされるため、制限が維持されます。双線形マップ $b$ は、最大 $\max(|M \times N|, |R|, \aleph_0)$ 要素を持つ $b(M \times N)$ によって生成されたサブモジュールで値を受け取ります。表現オブジェクトは [[テンソル積|テンソル積]] $M \otimes_R N$ であり、ユニバーサル双線形写像 $(m, n) \mapsto m \otimes n$ を持ちます。
4. $H \colon \mathsf{CBA} \to \mathsf{Set}$ が $B$ を $B$ のシーケンスのセット $B^{\mathbb{N}}$ に送信するようにします。これは忘却関手のコピーの産物であるため、制限が維持されます。それは表現可能ではありません。表現オブジェクトは、@sec:aft-question には存在しない、$\mathbb{N}$ 上の自由な完全なブール代数になります。したがって、定理によれば、必要なプロパティを持つペアのセットは存在しません。

代数トポロジーでは、ブラウンの表現可能性定理により、尖った接続された CW 複素体のホモトピー圏の反変関手はいつ表現可能であるかが決まります。ホモトピー圏には極限がほとんどなく、空間のくさびと Mayer-Vietoris 正方形に関する 2 つの弱い条件が @thm:aft-representable の極限の代わりになります。

::: check chk:aft-representable
1. $G$ をその要素のセット $a$ と $a^2 = 1$ に送信する関手 $\mathsf{Grp} \to \mathsf{Set}$ を表すグループはどれですか?
2. $X$ を $X \times X$ に送信する関手 $\mathsf{Set} \to \mathsf{Set}$ は制限を保持しますか?どのセットがそれを表していますか?
3. $G$ を順序の要素のセットに正確に $2$ で送信する関手 $\mathsf{Grp} \to \mathsf{Set}$ が制限を保持しないのはなぜですか?
:::
