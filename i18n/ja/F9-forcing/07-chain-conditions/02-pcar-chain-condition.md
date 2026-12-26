---
title: θチェーン条件
---

第 6 章では、アンチチェーンが数えられるポーズセットを使用しました。ここで、「可算」を「$\theta$ 未満のサイズ」に置き換えます。

::: definition def:pcar-cc (θチェーン条件)
$\theta$ を無限基数とします。強制法ポーズセット $\mathbb{P}$ は、**θ チェーン条件** を満たすか、$\mathbb{P}$ の各アンチチェーンのサイズが $\theta$ より小さい場合、*$\theta$-cc* を持ちます。
:::

@def:cnch-ccc の ccc は $\omega_1$-cc です。 $\theta \le \theta'$ の場合、$\theta$-cc は $\theta'$-cc を与えます。 $\theta$ が $M$ の無限基数であり、定義が $M$ で true の場合、ポーズセット $\mathbb{P} \in M$ は *in $M$* の $\theta$-cc を持ちます。つまり、$\mathbb{P}$ の各アンチチェーン $A \in M$ は、$M$ の $|A| < \theta$ を満たします。この名前は、アンチチェーンを整然としたチェーンに変えることができるブール代数に由来しています。

$\theta = \omega$ の場合は許可されます。すべてのアンチチェーンは有限であると言われています。 @exr:pcar-finite は、そのようなポーズセットが強制法には役に立たないことを示しています。

::: proposition prop:pcar-small (小さなポーズセット)
$|\mathbb{P}| < \theta$ の場合、$\mathbb{P}$ には $\theta$-cc があります。したがって、無限ポセット $\mathbb{P}$ には $|\mathbb{P}|^+$-cc があります。
:::

::: proof
アンチチェーンは $\mathbb{P}$ のサブセットです。
:::

## 近似値

次の補題には @lem:cnch-approximation が含まれており、これは $\theta = \omega_1$ の場合です。

::: lemma lem:pcar-approximation (小集合による近似)
$\theta$ を $M$ の無限基数とし、$\mathbb{P} \in M$ が $M$ の $\theta$-cc を持つようにし、$G$ を $M$ 上の $\mathbb{P}$ の汎用とする。 $A, B \in M$ とし、$f \in M[G]$ を $A$ から $B$ までの関数とします。次に、ドメイン $A$ を持つ関数 $F \in M$ があり、各 $a \in A$ には $f(a) \in F(a) \subseteq B$、$M$ には $|F(a)| < \theta$ が含まれます。
:::

::: proof
$\dot{f}$ を $f$ の名前にします。 @thm:fnam-truth によって、一部の $p \in G$ は、$\dot{f}$ が $\check{A}$ から $\check{B}$ までの関数であることを強制法します。 $a \in A$の場合は
$$ F(a) = \{b \in B : \text{there is a } q \le p \text{ with } q \Vdash \dot{f}(\check{a}) = \check{b}\} . $$
@thm:fnam-definability により、関数 $F$ は $M$ にあります。 $b = f(a)$にしましょう。一部の $r \in G$ は $\dot{f}(\check{a}) = \check{b}$ を強制法し、$p$ と $r$ は共通の拡張子 $q \in G$ を持ちます。つまり$b \in F(a)$。

$M$で$F(a)$を数えます。各 $b \in F(a)$ に対して、$q_b \le p$ と $q_b \Vdash \dot{f}(\check{a}) = \check{b}$ の条件を選択します。 $b \ne b'$の場合、$q_b \perp q_{b'}$×@lem:fnam-decide。したがって、$\{q_b : b \in F(a)\}$ はアンチチェーンであり、$b \mapsto q_b$ は 1 対 1 です。したがって、$M$の$|F(a)| < \theta$です。
:::

## 共同ファイナリティと枢機卿

$M$ の通常の基数 $\mu$ は、より小さい順序数からの $M[G]$ の関数が $\mu$ で共最終でない場合、通常のままです。すべての $\mu \ge \theta$ についてこれを証明します。残りはそれに続きます。

::: theorem thm:pcar-cc (θ チェーン条件では、θ 以降の基数が保存されます。)
$\theta$ を $M$ の無限の正規基数とし、$\mathbb{P} \in M$ が $M$ の $\theta$-cc を持つようにし、$G$ を $M$ 上の $\mathbb{P}$ の汎用とする。

1. $\lambda \in M$ が $\operatorname{cf}^M(\lambda) \ge \theta$ の極限順序の場合、$\operatorname{cf}^{M[G]}(\lambda) = \operatorname{cf}^M(\lambda)$。
2. $M$ の各正基数 $\kappa \ge \theta$ は、$M[G]$ の正基数です。
3. 順序数 $\kappa \ge \theta$ は、$M$ の基数である場合に限り、$M[G]$ の基数になります。
:::

::: proof
*通常の基数。* $\mu \ge \theta$ を $M$ の通常の基数とし、$\alpha < \mu$ とし、$f \in M[G]$ を $\alpha$ から $\mu$ までの関数とします。 $f$ は $\mu$ で制限されると主張します。 @lem:pcar-approximation から $F$ を取り出して、
$$ U = \bigcup_{\xi < \alpha} F(\xi) \in M . $$
$M$ では、各セット $F(\xi)$ のサイズは $\theta \le \mu$ より小さいため、$\mu$ が正規 (@lem:cof-bounded) であるため、$\sup F(\xi) < \mu$ になります。マップ $\xi \mapsto \sup F(\xi)$ は $M$ にあり、$\alpha$ から $\mu$ になります。 $\mu$ の規則性によって、これも制限されます。したがって、$U$ は $\mu$ で制限されます。 $f$ のすべての値は $U$ にあります。

*パート 1.* $\mu = \operatorname{cf}^M(\lambda)$ にしましょう。 $\mu \ge \theta$で$M$の常連枢機卿です。 $M$ の $c: \mu \to \lambda$ を増加させて最終的に一致させます。続いて$\operatorname{cf}^{M[G]}(\lambda) \le \mu$。ある $h \in M[G]$ が順序数 $\beta < \mu$ から $\lambda$ への余終関数であると仮定します。 $\xi < \beta$ の場合、$f(\xi)$ を $c(\zeta) \ge h(\xi)$ を含む最小の $\zeta < \mu$ とします。次に、$f: \beta \to \mu$ は $M[G]$ 内にあり、主張によれば、バインドされた $\zeta^* < \mu$ があります。つまり、すべての $\xi$ は $h(\xi) \le c(\zeta^*) < \lambda$ になります。これは、$h$ の選択と矛盾します。

*パート 2.* $\kappa \ge \theta$ を $M$ のレギュラーにします。パート 1、$\operatorname{cf}^{M[G]}(\kappa) = \kappa$ による。その共終端性に等しい無限順序数は、通常の基数です。

*パート 3.* セクション 7.1 に記載されているように、$M[G]$ の基数は $M$ の基数です。 $\kappa \ge \theta$ を $M$ の基数とします。 $M$ で正規の場合、パート 2 を使用します。$M$ で単数の場合、極限基数、および $\kappa > \theta$ です。したがって、$\kappa$ は、$M$ と $\theta \le \nu < \kappa$ の枢機卿 $\nu^+$ の最高値です。これらは $M$ (@thm:cof-successor-regular) では通常なので、$M[G]$ の基数になります。枢機卿の最高位は枢機卿である。
:::

$\theta = \omega_1$ の場合、これは @thm:cnch-ccc-cardinals です。他のケースは $\operatorname{cf}^M(\lambda) = \omega$ だけであり、問​​題は発生しません。一般に、この定理は $\theta$ より下の共終端性については何も述べていません。

::: pitfall
$\theta$-cc は、$\theta$ より下の枢機卿を保護しません。 $\operatorname{Fn}(\omega, \omega_1)$ のサイズは $\aleph_1$ なので、$\omega_2$-cc があり、$\omega_1$ が可算になります。この定理は、$\theta$ の下で何かが「起こる」とも述べていません。各 ccc ポーズセットには $\omega_2$-cc もあります。
:::

::: example ex:pcar-collapse-omega-one (ω₁の崩壊)
$\mathbb{P} = \operatorname{Fn}(\omega, \omega_1)^M$ にしましょう。 $M$ では、条件は $\omega \times \omega_1$ の有限サブセットであるため、$|\mathbb{P}| = \aleph_1$ および $\mathbb{P}$ には $\omega_2$-cc があります。 @thm:pcar-cc により、$\omega_2^M$ 以降の $M$ のすべての枢機卿は $M[G]$ の枢機卿になります。セクション 7.1 により、順序数 $\omega_1^M$ は $M[G]$ で数えられます。厳密には、$\omega_1^M$ と $\omega_2^M$ の間に順序数はなく、$M$ の基数になります。したがって、$\omega_2^M$ は $M[G]$ の最初の不可算基数であり、すべてが 1 ステップずつ進みます。

| $M[G]$の枢機卿 | $\omega$ | | | | $\omega_\omega$ | $\omega_{\omega + 1}$ |
| --- | --- | --- | --- | --- | --- | --- |
| $M$ の同じ順序数 | $\omega$ | | | | $\omega_\omega^M$ | $\omega_{\omega + 1}^M$ |

$M[G]$ の最初の 4 つの無限基数は、$\omega$、$\omega_2^M$、$\omega_3^M$、および $\omega_4^M$ です。 $1 + \omega = \omega$ 以降、$\omega_\omega$ ではシフトが表示されなくなりました。
:::

## サブセットのカウント

第 6 章では、$2^{\aleph_0}$ の値を見つけるために、素敵な名前 (@def:fnam-nice-name) を数えました。それぞれの無限基数に対して同じカウントが機能します。

::: proposition prop:pcar-power-bound (権力の上限)
$\kappa$ を $M$ の無限基数とし、$\mathbb{P} \in M$ を無限とし、$\mathbb{P}$ が $M$ の $\kappa^+$-cc を持つようにします。 $M$ で計算された $\nu = |\mathbb{P}|^\kappa$ とします。すると、$2^\kappa \le |\nu|$ は $M[G]$ で true になります。
:::

::: proof
私たちは$M$で働いています。アンチチェーンには最大でも $\kappa$ 要素があります。したがって、空ではない各アンチチェーンは $\kappa$ から $\mathbb{P}$ までの関数の範囲であり、アンチチェーンは最大でも $\nu$ あります。 @eq:fnam-nice-name では、$\kappa$ からアンチチェーンのセットへの関数によって、$\kappa$ のサブセットに適切な名前が付けられます。これらは最大でも $\nu^\kappa = |\mathbb{P}|^{\kappa \cdot \kappa} = \nu$ 個あります。 $(\sigma_\xi)_{\xi < \nu}$ を $M$ 内のこれらすべての名前のリストとします。

$M[G]$ では、マップ $\xi \mapsto (\sigma_\xi)_G$ が $\nu$ に定義されています。 @prop:fnam-nice-names により、$M[G]$ 内の $\kappa$ の各サブセットはその値の 1 つになります。つまり、$M[G]$の$|\mathcal{P}(\kappa)| \le |\nu|$。
:::

実際、$\nu$ は依然として $M[G]$ の枢機卿です。うちには$\nu \ge 2^\kappa > \kappa$がいて、@thm:pcar-ccが$\kappa^+$からカージナルスを守ります。ただし、$\kappa$自体は保護されません。 $M[G]$ の基数ではなくなった場合、$2^\kappa$ は $\mathcal{P}(\kappa)$ のサイズを表します。

::: check chk:pcar-chain-condition
1. $|\mathbb{P}| = \aleph_5$を$M$にします。 $M$ のどの枢機卿が確実に $M[G]$ の枢機卿であるか?
2. @thm:pcar-cc の証明は、$\theta$ が $M$ で正規であることをどこで使用しますか?
3. $G$ が $\operatorname{Fn}(\omega, \omega_2)^M$ でジェネリックである場合、$M[G]$ の最初の 3 つの無限基数は何ですか?
4. $\mathbb{P} \in M$ を $M$ で可算かつ無限とし、$M$ が GCH を満たすものとします。 $M[G]$ で $2^{\aleph_3}$ を検索します。
:::
