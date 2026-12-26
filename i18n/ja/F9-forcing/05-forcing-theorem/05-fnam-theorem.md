---
title: 強制定理
---

@ex:fnam-star-computation の名前については、条件 $a$ のみが $a \Vdash^* \tau = \check{1}$ を満たすと計算しました。そして、$a$ は、$\tau = \check{1}$ を強制法する唯一の条件です。これは、すべての公式、すべてのポーズ、すべての名前に当てはまります。

このセクションでは、$M$ は ZFC の可算推移モデル、$\mathbb{P} \in M$ は強制法ポーズセット、$\Vdash^*$ は $M$ で読み取られます。フィルター $G$ は、常に $\mathbf{V}$ 内の $\mathbb{P}$ のサブセットです。

## 真実との関係から

::: lemma lem:fnam-star-truth (真実と⊩*)
$G$ を $M$ 上の $\mathbb{P}$ の汎用とし、$\varphi(\bar{x})$ を式とし、$\bar{\tau}$ を $M^{\mathbb{P}}$ の名前とします。それから
$$ \varphi(\bar{\tau}_G) \text{ is true in } M[G] \iff p \Vdash^* \varphi(\bar{\tau}) \text{ for some } p \in G . $$ {#eq:fnam-star-truth}
:::

ここがこの章のテクニカルセンターです。証明には 2 つの部分があります。1 つは名前のレベルでの帰納法による等価性とメンバーシップであり、次に他の式は式での帰納法です。どちらの部分にも 1 つの方法があります。真実から条件に進むために、メンバーが問題を決定する $M$ で密なセットを構築し、$G$ がそれを満たします。最初の読み取りでは、アトミックの場合のステップ 2 をスキップして、最初に否定のステップを読み取ることができます。

::: proof
この証明のすべての条件セットは、$\Vdash^*$ から $M$ での分離によって定義されます。つまり、これらは $M$ の要素です。 「濃い」というのは絶対的なものです。

*原子式、ステップ 1.* $\sigma, \tau \in M^{\mathbb{P}}$ と $S = \operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)$ とします。 $\pi, \rho \in S$ の場合は常に、@eq:fnam-star-truth が $\pi = \rho$ に対して true であると想定します。これが $\pi \in \nu$ に当てはまることを示します。ここで、$\pi \in S$ および $\nu$ は、$\sigma$ または $\tau$ です。

$\pi_G \in \nu_G$ にしましょう。次に、$r \in G$ および $\pi_G = \rho_G$ を含むエントリ $(\rho, r) \in \nu$ があります。仮定により、一部の $s \in G$ は $s \Vdash^* \pi = \rho$ を満たします。 $p \in G$ を $r$ と $s$ の共通拡張子とします。次に、各 $q \le p$ は $q \le r$ および $q \Vdash^* \pi = \rho$ を満たします。したがって、条項 2 のセットには、$q \le p$ と $p \Vdash^* \pi \in \nu$ がすべて含まれます。

ここで、$p \in G$ と $p \Vdash^* \pi \in \nu$ とします。一部のエントリ $(\rho, r) \in \nu$ の $q \le p$ と $q \le r$ および $q \Vdash^* \pi = \rho$ のセットは、$p$ よりも下に密集しています。 @prop:fpos-dense-below とは、$G$ の中にそのような $q$ があります。次に、$q \le r$以来、$r \in G$です。したがって、仮定では $\rho_G \in \nu_G$、および $\pi_G = \rho_G$ となります。したがって、$\pi_G \in \nu_G$。

*原子式、ステップ 2。* 同じ仮定の下で、$\sigma = \tau$ に対する @eq:fnam-star-truth を示します。

$p \in G$ と $p \Vdash^* \sigma = \tau$ とします。 $\sigma_G$ の要素を取得します。一部の$\pi \in \operatorname{dom}(\sigma)$は$\pi_G$です。ステップ 1 により、一部の $s \in G$ は $s \Vdash^* \pi \in \sigma$ を満たします。 $q \in G$ を $p$ と $s$ の共通拡張子とします。次に、$q \Vdash^* \pi \in \sigma$、$q \le p$ は $q \Vdash^* \pi \in \tau$ になります。ステップ1、$\pi_G \in \tau_G$で。つまり$\sigma_G \subseteq \tau_G$、同様に$\tau_G \subseteq \sigma_G$です。

では、$\sigma_G = \tau_G$ にしてみましょう。 $D$ を、次の 3 つのプロパティのいずれかを持つ条件 $r$ のセットとします。

- $r \Vdash^* \sigma = \tau$;
- $r \Vdash^* \pi \in \sigma$ および $r \Vdash^* \neg\, \pi \in \tau$ を含む $\pi \in S$ があります。
- $r \Vdash^* \pi \in \tau$ および $r \Vdash^* \neg\, \pi \in \sigma$ を含む $\pi \in S$ があります。

$D$ のセットは密度が高くなります。 $p \in \mathbb{P}$ とし、$p \Vdash^* \sigma = \tau$ が false であると仮定します。条項 1 には、$\pi \in S$ と $q \le p$ があり、$q$ は 2 つのメンバーシップ ステートメントの 1 つ、たとえば $q \Vdash^* \pi \in \sigma$ を正確に満たします。この場合、$q \Vdash^* \pi \in \tau$ は false となり、@lem:fnam-star-rules のパート 3 によって、一部の $r \le q$ は $r \Vdash^* \neg\, \pi \in \tau$ を満たします。ということで$r \in D$。

$G$ は汎用なので、$r \in G \cap D$ があります。 $r$ に 2 番目のプロパティがあるとします。次に、ステップ 1 によって $\pi_G \in \sigma_G = \tau_G$ が生成され、再度ステップ 1 によって一部の $s \in G$ が $s \Vdash^* \pi \in \tau$ を満たすようになります。 $r$ と $s$ の共通拡張は、@lem:fnam-star-rules のパート 4 に対して、$\pi \in \tau$ とその否定の両方を満たします。 3 番目のプロパティも同様に不可能です。ということで$r \Vdash^* \sigma = \tau$。

*原子式、すべての名前。* @eq:fnam-levels によると、$S$ のペアのレベルの最大値は $(\sigma, \tau)$ よりも小さくなります。したがって、ステップ 2 では、この最大値に関する帰納法によってすべての方程式の主張を証明します。ここで、ステップ 1 の仮定がすべての名前に当てはまります。したがって、ステップ 1 では、すべてのステートメント $\pi \in \tau$ の主張が証明されます。これを $\sigma = \{(\pi, \mathbb{1})\}$ および $\tau$ に使用すると、$\pi \in S$ になります。

*否定。* $\varphi$ に対してこの主張が正しいと仮定し、$\varphi(\bar{\tau})$ に対して $\varphi$ を書き込みます。セット
$$ D = \{p \in \mathbb{P} : p \Vdash^* \varphi \text{ or } p \Vdash^* \neg \varphi\} $$
@lem:fnam-star-rulesのパート3が濃いです。したがって、一部の $p \in G$ は $D$ 内にあります。共通の拡張機能が両方を満たすことになるため、$G$ の 2 つのメンバーは $\varphi$ と $\neg \varphi$ を満たすことはできません。したがって、$G$ では 2 つのケースのうちの 1 つが正確​​に発生します。 $G$ の一部のメンバーが $p \Vdash^* \varphi$ を満たす場合、$M[G]$ では $\varphi$ が真になります。該当するものがない場合、$M[G]$ の $\varphi$ は false になります。したがって、$p \in G$ が $p \Vdash^* \neg \varphi$ を満たす場合に限り、$M[G]$ では $\neg \varphi$ が真となります。

*結合* $p, q \in G$ が $p \Vdash^* \varphi$ および $q \Vdash^* \psi$ を満たす場合、$G$ の共通拡張子は $\varphi \wedge \psi$ を満たします。逆は明らかです。

*量化子。* $p \in G$ および $p \Vdash^* \forall x\, \varphi(x)$ とします。次に、各 $\tau \in M^{\mathbb{P}}$ の $p \Vdash^* \varphi(\tau)$ なので、各 $\varphi(\tau_G)$ は $M[G]$ で true になります。 $M[G]$ のすべての要素がそのような値です。したがって、$\forall x\, \varphi(x)$ は $M[G]$ で true になります。逆に、$D$ を $p \Vdash^* \forall x\, \varphi(x)$、または $\tau \in M^{\mathbb{P}}$ の $p \Vdash^* \neg \varphi(\tau)$ などの条件 $p$ のセットとします。それは密です。$p \Vdash^* \forall x\, \varphi(x)$ が偽の場合、一部の $\tau$ については $p \Vdash^* \varphi(\tau)$ が偽となり、一部の $r \le p$ は $r \Vdash^* \neg \varphi(\tau)$ を満たします。 $p \in G \cap D$ を取得してください。 $p \Vdash^* \neg \varphi(\tau)$ の場合、否定のステップにより $M[G]$ では $\varphi(\tau_G)$ が false になります。 $M[G]$ で $\forall x\, \varphi(x)$ が true の場合、これは不可能です。つまり$p \Vdash^* \forall x\, \varphi(x)$。
:::

証明で $G$ がどのように使用されているかを振り返ってください。これはフィルターであり、$M$ の特定の密なセットを満たします。否定のステップに密集合 $D$ がないと、ステートメントは $M[G]$ で true になり、$G$ のメンバーによって強制法されない可能性があります。

## 2つの定理

::: theorem thm:fnam-truth (延長線上にある真実)
$\varphi(\bar{x})$ を式とし、$\bar{\tau}$ を $M^{\mathbb{P}}$ 内の名前とし、$G$ を $M$ 上の $\mathbb{P}$ 上の汎用とします。次に、$p \Vdash \varphi(\bar{\tau})$ を持つ $p \in G$ が存在する場合に限り、$\varphi(\bar{\tau}_G)$ は $M[G]$ で true になります。
:::

::: theorem thm:fnam-definability (強制の定義可能性)
$\varphi(\bar{x})$を式とします。 ZFC の各可算推移モデル $M$、各強制法ポーズセット $\mathbb{P} \in M$、各 $p \in \mathbb{P}$、および $M^{\mathbb{P}}$ のすべての $\bar{\tau}$ について、
$$ p \Vdash \varphi(\bar{\tau}) \iff p \Vdash^* \varphi(\bar{\tau}) \text{ is true in } M . $$ {#eq:fnam-definability}
したがって、$p$ と $\bar{\tau}$ の間の関係 $p \Vdash \varphi(\bar{\tau})$ は、パラメータ $\mathbb{P}$ を使用した式によって $M$ で定義されます。特に$\{p \in \mathbb{P} : p \Vdash \varphi(\bar{\tau})\} \in M$。
:::

2 つの定理を合わせて **強制法定理** となります。まず 2 番目を証明します。

::: proof
*@thm:fnam-definability の証明。* $p \Vdash^* \varphi(\bar{\tau})$ とし、$G$ を $p \in G$ を持つ汎用フィルターとします。 @lem:fnam-star-truth により、$M[G]$ では $\varphi(\bar{\tau}_G)$ が真になります。つまり$p \Vdash \varphi(\bar{\tau})$。

ここで、$p \Vdash^* \varphi(\bar{\tau})$ が false であると仮定します。 @lem:fnam-star-rules のパート 3 により、一部の $q \le p$ は $q \Vdash^* \neg \varphi(\bar{\tau})$ を満たします。 $M$ は可算であるため、$q \in G$ (@cor:fpos-generic-exists) を備えた汎用フィルター $G$ があります。次に、$M[G]$ by @lem:fnam-star-truth では、$p \in G$、$\varphi(\bar{\tau}_G)$ は false になります。したがって、$p$ は $\varphi(\bar{\tau})$ を強制法しません。

*@thm:fnam-truth の証明。* $p \in G$ と $p \Vdash \varphi(\bar{\tau})$ の場合、定義により $M[G]$ では $\varphi(\bar{\tau}_G)$ が真になります。 $M[G]$ で $\varphi(\bar{\tau}_G)$ が true の場合、@lem:fnam-star-truth は $p \Vdash^* \varphi(\bar{\tau})$ を含む $p \in G$ を返します。 @thm:fnam-definability によって、$p \Vdash \varphi(\bar{\tau})$ になります。
:::

これからは、両方のリレーションに対して $\Vdash$ と書きます。

::: corollary cor:fnam-rules (強制関係のルール)
$\varphi, \psi$ を、$M^{\mathbb{P}}$ の名前を持つ強制法言語のステートメントとします。

1. $\{q \le p : q \Vdash \varphi\}$ が $p$ よりも密である場合に限り、$p \Vdash \varphi$。
2. $q \le p$ がない場合に限り、$p \Vdash \neg \varphi$ は $\varphi$ を強制法します。
3. $\varphi$ または $\psi$ を強制法する $q \le p$ のセットが $p$ より下に密である場合に限り、$p \Vdash \varphi \vee \psi$。
4. $\varphi$ を強制法する各 $q \le p$ が $\psi$ も強制法する場合に限り、$p \Vdash \varphi \to \psi$。
5. $p \Vdash \exists x\, \varphi(x)$ は、一部の $\tau \in M^{\mathbb{P}}$ の $q \le p$ と $q \Vdash \varphi(\tau)$ のセットが $p$ より下に密である場合に限ります。
6. 各条件には、$\varphi$ を決定する拡張子があります。
:::

::: proof
@thm:fnam-definability とは、@lem:fnam-star-rules のルール、@def:fnam-star および @lem:fnam-star-derived の第 3 項です。
:::

::: example ex:fnam-rules-used (フィルターのない証明)
ルールを適用して、$\mathbb{1}$ が @ex:fnam-cohen-name の名前 $\dot{c}$ に対して「$\dot{c}$ は無限である」ことを強制法することを再度示します。 $q \Vdash \tau \in \check{\omega}$ の場合、@def:fnam-star の条項 2 により、一部の $m \in \omega$ に対する $r$ と $r \Vdash \tau = \check{m}$ の条件が $q$ よりも下に密になります。したがって、@cor:fnam-rules のルール 1 によれば、各 $m \in \omega$ に対してこれを示すだけで十分です。$\mathbb{1}$ は、$\dot{c}$ に要素 $n \ge m$ を持たせることを強制法します。 @cor:fnam-rules のルール 5 により、各条件 $p$ の下に、条件 $q$ および数値 $n \ge m$ と $q \Vdash \check{n} \in \dot{c}$ が必要になります。 $n \ge m$ を $p$ のドメイン外とし、$q = p \cup \{(n, 1)\}$ とします。 $\dot{c}$ のエントリ $(\check{n}, \{(n, 1)\})$ は $q \Vdash \check{n} \in \dot{c}$ になります。
:::

このような証明は $M$ で発生します。彼らは条件と名前についてのみ話します。ほとんどの強引な議論はこうなる。

## スキーマとその理由

2 つの定理は単一の定理ではありません。各式 $\varphi$ には 1 つの定理があり、その証明は $\varphi$ の構築に従います。 @eq:fnam-definability の式「$p \Vdash^* \varphi(\bar{\tau})$」は、$\varphi$ ごとに異なる式です。

$M$ でこれをすべての $\varphi$ に対して同時に実行する 1 つの式 $\Phi(p, \ulcorner \varphi \urcorner, x)$ は存在できません。 $\{\mathbb{1}\}$のポーズを取ります。フィルタは $\{\mathbb{1}\}$ および $M[G] = M$ のみです。次に、$\mathbb{1} \Vdash \varphi(\check{x})$ は、$M$ で $\varphi(x)$ が true であると言います。したがって、$\Phi$ は、$M$ の式によって $M$ の真理を定義します。これは真実に関するタルスキーの定理によって不可能です。@thm:inc-tarski は算術的にそれを述べており、同じ証明が $M$ にも当てはまります。

*アトミック* 式の場合、再帰による定義が 1 つあります。これは、$\Delta_0$ 式の組み合わせ (@exr:fnam-delta-zero)、および各固定 $n$ の量化子の最大 $n$ ブロックを含む式にも当てはまります。

::: check chk:fnam-theorem
1. 否定のステップでは、$G$ が密集合に一致することを正確にどこで使用しますか?
2. $\mathbb{1}$ を $\{\mathbb{1}, a, b\}$ のフィルターの唯一のメンバーとする。このフィルターは汎用ではありません。値に対して true であり、$\mathbb{1}$ が強制法しない、$\{(\emptyset, a)\}$ という名前のステートメントを見つけます。
3. @thm:fnam-definability の証明のどの部分で $M$ が可算であることが必要ですか?
4. $p \Vdash \varphi \to \psi$ とし、$q$ を $p$ と互換性のある $q \Vdash \varphi$ にします。 $\psi$を強制法する条件はありますか?
:::
