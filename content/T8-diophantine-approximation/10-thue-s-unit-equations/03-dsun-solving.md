---
title: Solving one cubic equation
---

In T2 the equation $y^2 + 26 = x^3$ led to the Thue equation
$$ s^3 - 9st^2 - 2t^3 = 1 $$ {#eq:dsun-index-eq}
(@eq:idfn-thue). Each integer solution $(s, t)$ gives a solution $(x, y)$ in the class of the prime $\mathfrak{q}$ above $3$, and $(s, t) = (1, 0)$ gives $(3, 1)$. T2 stopped there, because finding all units of a cubic field with no term $\theta^2$ needed more tools. We now solve @eq:dsun-index-eq completely, with the stated theorem of Matveev (@thm:dbak-matveev) as the only fact without proof.

## The field

Let $\theta$ be a root of $f = t^3 - 9t - 2$ and $K = \mathbb{Q}(\theta)$ (@eq:idfn-theta). The three roots are real:
$$ \theta_1 = -2.88202054485706864\ldots, \qquad \theta_2 = -0.22346207166923527\ldots, \qquad \theta_3 = 3.10548261652630391\ldots . $$
So $K$ is totally real, with $r = 2$ fundamental units. The discriminant of $f$ is $-4(-9)^3 - 27 \cdot 2^2 = 2808 = 2^3 \cdot 3^3 \cdot 13$. It is not a square, so the splitting field $K'$ of $f$ has degree $6$, and it is real.

*The ring of integers is $\mathbb{Z}[\theta]$.* By @thm:nrmd-index the square of the index $[\mathcal{O}_K : \mathbb{Z}[\theta]]$ divides $2808$, so the index divides $6$. The polynomial $f(t - 1) = t^3 - 3t^2 - 6t + 6$ is an Eisenstein polynomial at $3$, so $3$ does not divide the index (@lem:nrmd-eisenstein). If $2$ divided it, one of the seven numbers $(a + b\theta + c\theta^2)/2$ with $a, b, c \in \{0, 1\}$, not all $0$, would be an algebraic integer. A computation of their characteristic polynomials shows that each has a coefficient that is not an integer. So $\mathcal{O}_K = \mathbb{Z}[\theta]$ and $d_K = 2808$.

## Two fundamental units

A search finds the units
$$ \varepsilon_1 = 1 + 9\theta - 3\theta^2, \qquad \varepsilon_2 = 1 + 4\theta - 2\theta^2 $$
of norm $1$. Their logarithmic vectors (@def:unth-log) are
$$ v_1 = (3.90915, 0.14925, -4.05840), \qquad v_2 = (3.30101, -5.07021, 1.76919), $$
with $\lvert v_1\rvert^2 = 31.774$ and $\lvert v_2\rvert^2 = 39.734$.

::: example ex:dsun-units (The units are fundamental)
Every unit of $K$ is $\pm\varepsilon_1^a\varepsilon_2^b$ with $a, b \in \mathbb{Z}$, and the regulator is $R_K = 20.3128560863137\ldots$.

First, a complete search lists all units $\varepsilon$ with $\lvert\operatorname{Log}_K(\varepsilon)\rvert^2 \leq 45$. For such a unit each coordinate $l_i$ satisfies $l_i^2 \leq \frac23 \cdot 45 = 30$, as the coordinates add up to $0$. So $\lvert\sigma_i(\varepsilon)\rvert \leq e^{\sqrt{30}} < 240$ for $i = 1, 2, 3$. As $\mathcal{O}_K = \mathbb{Z}[\theta]$, we have $\varepsilon = x_0 + x_1\theta + x_2\theta^2$ with integers $x_i$, and the three conjugates determine the $x_i$ by a Vandermonde system. This bounds the $x_i$, and a search of the box finds exactly ten units: $\pm1$, $\pm\varepsilon_1^{\pm1}$ and $\pm\varepsilon_2^{\pm1}$.

Second, let $\Lambda'$ be the lattice of $v_1$ and $v_2$. Every point $w$ of the plane $H$ is $w = sv_1 + tv_2$ with real $s, t$, and rounding $s$ and $t$ gives a point of $\Lambda'$ at a distance of at most $\frac12(\lvert v_1\rvert + \lvert v_2\rvert) = 5.97$ from $w$. Suppose that the unit lattice $\Lambda_K$ had a vector $w \notin \Lambda'$. Its difference from the nearest point of $\Lambda'$ is a vector of $\Lambda_K$, not in $\Lambda'$, of square length at most $5.97^2 < 35.7$. It belongs to a unit that is not on the list, a contradiction. So $\Lambda_K = \Lambda'$, the units are as claimed, and $\mu_K = \{\pm1\}$ since $K$ is real. The regulator is the absolute value of each $2 \times 2$ minor of the matrix with the rows $v_1$, $v_2$ (@def:unth-regulator), and all three minors give $20.3128560863137\ldots$.
:::

@fig:dsun-units shows the unit lattice in the plane $H$.

::: figure fig:dsun-units {fig=t8-dsun-units width=0.8}
The logarithmic vectors of the units $\varepsilon_1^a\varepsilon_2^b$ for $\lvert a\rvert, \lvert b\rvert \leq 3$, in the plane $H$ drawn with the first two coordinates. A solution of @eq:dsun-index-eq has one conjugate $\beta_{i_0}$ near $0$ and two of size at least $1.659$. So its vector lies in one of the three shaded sectors, where one coordinate is negative and the other two are at least $\log1.659$. Only the point $0$ of the solution $(1, 0)$ is outside.
:::

## The linear form

Let $(s, t)$ be a solution with $t \neq 0$. Put $\beta_i = s - t\theta_i$, so that $\beta_1\beta_2\beta_3 = 1$, and $\beta = s - t\theta = \pm\varepsilon_1^a\varepsilon_2^b$ by @ex:dsun-units. Let $i_0$ be the index with the smallest $\lvert\beta_{i_0}\rvert$, and $(i_0, j, k)$ the three indices. We follow @prop:dsun-to-logarithms with absolute values and explicit constants.

*Sizes.* The smallest gap between two roots is $g = \lvert\theta_1 - \theta_2\rvert = 2.65856$. As $\lvert\beta_{i_0}\rvert \leq 1$, we get $\lvert\beta_l\rvert \geq g\lvert t\rvert - 1 \geq 1.659$ for $l \neq i_0$. So $\lvert\beta_{i_0}\rvert \leq 1/1.659^2 < 0.364$. Put $L = -\log\lvert\beta_{i_0}\rvert > 0$. The other two logarithms are positive with the sum $L$. So all three are at most $L$ in absolute value.

*Exponents.* The vector $(\log\lvert\beta_1\rvert, \log\lvert\beta_2\rvert, \log\lvert\beta_3\rvert)$ equals $av_1 + bv_2$. Solving with two coordinates and the inverse of a $2 \times 2$ minor gives $\lvert a\rvert \leq \mu_aL$ and $\lvert b\rvert \leq \mu_bL$, where $\mu_a = 0.249606$ and $\mu_b = 0.199795$ are the smallest row sums of the absolute values of the three inverse matrices.

*The small number.* By @eq:dsun-gamma with $i = i_0$, the number
$$ \Gamma = \delta\frac{\beta_j}{\beta_k} - 1 = \frac{(\theta_j - \theta_k)\beta_{i_0}}{(\theta_{i_0} - \theta_j)\beta_k}, \qquad \delta = \frac{\theta_{i_0} - \theta_k}{\theta_{i_0} - \theta_j}, $$
is not $0$, and $\lvert\Gamma\rvert \leq K_0e^{-L}$ with
$$ K_0 = \max\frac{\lvert\theta_j - \theta_k\rvert}{\lvert\theta_{i_0} - \theta_j\rvert\,(g - 1)} = 1.35790 , $$
the maximum over the six orders of the indices. So $\lvert\Gamma\rvert \leq 1.358 \cdot 0.364 < \frac12$. Then $\delta\beta_j/\beta_k > 0$, the signs of $\beta$ cancel in the quotient, and
$$ \Lambda = a\log\alpha_1 + b\log\alpha_2 + \log\alpha_3, \qquad \alpha_1 = \Bigl\lvert\frac{\sigma_j(\varepsilon_1)}{\sigma_k(\varepsilon_1)}\Bigr\rvert,\ \alpha_2 = \Bigl\lvert\frac{\sigma_j(\varepsilon_2)}{\sigma_k(\varepsilon_2)}\Bigr\rvert,\ \alpha_3 = \lvert\delta\rvert , $$ {#eq:dsun-cubic-form}
satisfies $e^\Lambda = 1 + \Gamma$ and $\lvert\Lambda\rvert \leq 2\lvert\Gamma\rvert < 2K_0e^{-L}$.

## The first bound

All $\alpha_l$ are positive numbers of the real field $K'$ of degree $d = 6$. For a unit $\varepsilon$ of degree $3$ the height is $h(\varepsilon) = \frac16\lVert\operatorname{Log}_K(\varepsilon)\rVert_1$, and $h(\alpha_1) \leq 2h(\varepsilon_1)$ (@prop:dbak-height-rules). So we may take
$$ A_1 = 2\lVert v_1\rVert_1 = 16.2336, \qquad A_2 = 2\lVert v_2\rVert_1 = 20.2808, \qquad A_3 = 6 \cdot 2\bigl(2h(\theta) + \log2\bigr) = 25.8511 , $$
with $h(\theta) = \frac13\log\lvert\theta_1\theta_3\rvert = 0.730554$. Each $A_l$ is at least $\lvert\log\alpha_l\rvert$ and at least $0.16$. Let $B = \max(\lvert a\rvert, \lvert b\rvert, 1)$. @thm:dbak-matveev with $n = 3$ gives
$$ \log\lvert\Gamma\rvert > -1.4 \cdot 30^6 \cdot 3^{4.5} \cdot 6^2(1 + \log6)(1 + \log B)A_1A_2A_3 = -1.22479 \cdot 10^{17}(1 + \log B) . $$
On the other side $\log\lvert\Gamma\rvert \leq \log K_0 - L \leq \log K_0 - B/\mu$ with $\mu = \max(\mu_a, \mu_b)$. So
$$ \frac B\mu < \log K_0 + 1.22479 \cdot 10^{17}(1 + \log B) , $$
and this fails for $B \geq 2 \cdot 10^{18}$. Hence $\lvert a\rvert, \lvert b\rvert < 2 \cdot 10^{18}$.

## Two reductions

Fix the order $(i_0, j, k)$ and divide @eq:dsun-cubic-form by $\log\alpha_2$. With $\tau = \log\alpha_1/\log\alpha_2$ and $\nu = \log\alpha_3/\log\alpha_2$ we get
$$ \lvert a\tau + b + \nu\rvert < \frac{2K_0}{\lvert\log\alpha_2\rvert}\bigl(e^{1/\mu_a}\bigr)^{-\lvert a\rvert} , $$
since $L \geq \lvert a\rvert/\mu_a$. This is @eq:dbak-reduction with $n = \lvert a\rvert$, $m = -b$, the number $\tau$ or $-\tau$ according to the sign of $a$, $A = 2K_0/\lvert\log\alpha_2\rvert$ and $B = e^{1/\mu_a}$. The sign does not change $\lVert\tau q\rVert$. In the same way, division by $\log\alpha_1$ bounds $\lvert b\rvert$.

For each of the three choices of $i_0$ and for $a$ and $b$, the program takes the first convergent denominator $q > 6M$ of $\tau$ with $\varepsilon = \lVert\nu q\rVert - M\lVert\tau q\rVert > 0$ (@lem:dbak-reduction). With $M = 2 \cdot 10^{18}$ these $q$ lie between $1.4 \cdot 10^{19}$ and $2.6 \cdot 10^{20}$, with $\varepsilon$ between $0.083$ and $0.363$. The new bounds are $\lvert a\rvert \leq 12$ and $\lvert b\rvert \leq 9$. A second round with $M = 12$ uses the denominators $434$, $267$, $144$, $749$, $118$ and $499$, and gives $\lvert a\rvert \leq 2$ and $\lvert b\rvert \leq 1$.

::: algorithm alg:dsun-solve (A cubic Thue equation with three real roots) {lean="none: an algorithm with interval arithmetic, not a theorem"}
Input: a monic cubic $f$ with three real roots, two fundamental units of $\mathbb{Z}[\theta]$, and $m = 1$. Output: all integer solutions of $\operatorname{N}(s - t\theta) = 1$.

1. Compute the roots, the vectors $v_1$, $v_2$, the numbers $\mu_a$, $\mu_b$, $K_0$, $A_1$, $A_2$, $A_3$ in interval arithmetic.
2. Solve $B/\mu < \log K_0 + C(1 + \log B)$ for the first bound $M$.
3. For each $i_0$ and for $a$ and $b$, find a convergent $q > 6M$ with $\varepsilon > 0$, and the new bound from @lem:dbak-reduction. Repeat while the bound decreases.
4. For all $(a, b)$ in the final box, compute $\pm\varepsilon_1^a\varepsilon_2^b$ exactly, and keep those with no term $\theta^2$.
5. Add the solutions with $t = 0$.
:::

The program of this chapter carries out the algorithm with intervals whose end points are exact fractions with denominator $2^{320}$, so it works with about $96$ decimal digits. Every inequality above is checked on intervals, so the computation is a proof. @fig:dsun-pipeline shows the steps with their bounds.

::: figure fig:dsun-pipeline {fig=t8-dsun-pipeline width=0.9}
The steps of the solution of @eq:dsun-index-eq, with the bound for $\max(\lvert a\rvert, \lvert b\rvert)$ after each step on a logarithmic scale: $2 \cdot 10^{18}$ from Matveev's theorem, $12$ after the first reduction, $2$ after the second, and the one solution $(0, 0)$ that the search finds.
:::

## The answer

::: proposition prop:dsun-index-equation (The only solution) {lean="none: rests on the stated theorem of Matveev and on a computation with intervals"}
Assume @thm:dbak-matveev. The only integer solution of $s^3 - 9st^2 - 2t^3 = 1$ is $(s, t) = (1, 0)$.
:::

::: proof
For $t = 0$ we need $s^3 = 1$, so $s = 1$. For $t \neq 0$ the bound and the two reductions give $\lvert a\rvert \leq 2$ and $\lvert b\rvert \leq 1$. Among the $30$ numbers $\pm\varepsilon_1^a\varepsilon_2^b$ in this box, only $\pm1$ have no term $\theta^2$, and they give $t = 0$. So there is no solution with $t \neq 0$.
:::

The part that is a proof is the bound and the two reductions, together with the search in the final box of $15$ exponent pairs. A direct search over $\lvert t\rvert \leq 3000$ also finds only $(1, 0)$. It is a check of the program, not a part of the proof.

*Back to T2.* With the conjugate class, the solution $(1, 0)$ gives only $(3, \pm1)$. Together with the principal class of T2 this proves @rem:idfn-all-solutions: the only integer solutions of $y^2 + 26 = x^3$ are $(3, \pm1)$ and $(35, \pm207)$. Our proof rests on Matveev's theorem, and the proof that T2 cites uses elliptic curves [@gebelpethozimmer1998].

*Generators of the ring of integers.* An element $\alpha \in \mathcal{O}_K$ generates the ring, $\mathbb{Z}[\alpha] = \mathcal{O}_K$, when its index is $1$ (@def:nrmd-index). Write $\alpha = c + x\theta + y\theta^2$ with integers $c, x, y$. As $\theta_1 + \theta_2 + \theta_3 = 0$,
$$ \sigma_i(\alpha) - \sigma_j(\alpha) = (\theta_i - \theta_j)\bigl(x + y(\theta_i + \theta_j)\bigr) = (\theta_i - \theta_j)(x - y\theta_k) $$
for $\{i, j, k\} = \{1, 2, 3\}$. By @thm:nrmd-index the index of $\alpha$ is therefore $\lvert x^3 - 9xy^2 - 2y^3\rvert$, the absolute value of the form of @eq:dsun-index-eq. Index $1$ means a solution of @eq:dsun-index-eq up to the sign of $(x, y)$. So, by @prop:dsun-index-equation, the generators of $\mathcal{O}_K$ are exactly the numbers $c \pm \theta$ with $c \in \mathbb{Z}$: up to sign and translation, $\theta$ is the only one.

::: check chk:dsun-solving
1. Check that $\operatorname{N}(\varepsilon_2) = 1$ from the three conjugates $\sigma_i(\varepsilon_2) = 1 + 4\theta_i - 2\theta_i^2$.
2. Why does $\lvert\Gamma\rvert < \frac12$ imply that $\delta\beta_j/\beta_k$ is positive?
3. How many exponent pairs $(a, b)$ does the final search test, and how many numbers $\pm\varepsilon_1^a\varepsilon_2^b$?
:::
