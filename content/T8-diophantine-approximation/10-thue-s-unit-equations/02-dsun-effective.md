---
title: A bound for the solutions
---

The proof of @thm:dsun-thue finds the solutions only up to a finite set of unknown size. Here we bound all solutions by a number that we can compute. The tool is the unit theorem of T2 together with a lower bound for a linear form in logarithms from Section 6.6.

## A monic form and its field

Let $F$ be an irreducible form of degree $n \geq 3$ with integer coefficients and leading coefficient $a_0$. The form $G(X, y) = a_0^{n-1}F(X/a_0, y)$ has integer coefficients and leading coefficient $1$, and $F(x, y) = m$ gives $G(a_0x, y) = a_0^{n-1}m$. So we may assume that $F$ is monic. Then $F(t, 1)$ has a root $\theta$ that is an algebraic integer. Let $K = \mathbb{Q}(\theta)$, with the embeddings $\sigma_1, \dots, \sigma_n$ and $\theta_l = \sigma_l(\theta)$. For integers $x, y$ put
$$ \beta = x - \theta y \in \mathbb{Z}[\theta], \qquad \beta_l = \sigma_l(\beta) = x - \theta_ly . $$
Then $\operatorname{N}(\beta) = \beta_1\cdots\beta_n = F(x, y)$. So a solution of $F(x, y) = m$ gives an algebraic integer $\beta$ of norm $m$ of a special shape: its coefficient of $\theta^2, \dots, \theta^{n-1}$ is $0$.

By @prop:unth-norm-equation the elements of norm $m$ fall into finitely many classes modulo the units of norm $1$. By @thm:unth-dirichlet the units are $\zeta\varepsilon_1^{b_1}\cdots\varepsilon_r^{b_r}$ with a root of unity $\zeta$, a fixed system of fundamental units and $r = r_1 + r_2 - 1$. Hence there is a finite set $M$ of elements of norm $m$ such that every $\beta$ of norm $m$ is
$$ \beta = \mu\,\varepsilon_1^{b_1}\cdots\varepsilon_r^{b_r}, \qquad \mu \in M,\ b_1, \dots, b_r \in \mathbb{Z} . $$ {#eq:dsun-beta-units}
The root of unity goes into $\mu$. The finite set and the units can be computed (T2, Chapter 7).

## Siegel's identity

Three of the numbers $\beta_l$ satisfy a linear relation with fixed coefficients. For three different indices $i, j, k$,
$$ (\theta_i - \theta_k)\beta_j - (\theta_i - \theta_j)\beta_k = (\theta_j - \theta_k)\beta_i , $$ {#eq:dsun-siegel-identity}
since the terms with $x$ cancel on the left, and so do the terms $\theta_i\theta_jy$ and $\theta_i\theta_ky$. This needs $n \geq 3$. If $\beta_i$ is tiny, the left side is nearly $0$, and the quotient $\beta_j/\beta_k$ is nearly the fixed number $(\theta_i - \theta_j)/(\theta_i - \theta_k)$. By @eq:dsun-beta-units the quotient is a product of powers, and its logarithm is a linear form in logarithms.

::: proposition prop:dsun-to-logarithms (From a large solution to a small linear form) {lean="none: Mathlib has the unit theorem but no linear forms in logarithms"}
Let $F$ be monic and irreducible of degree $n \geq 3$, and $m \neq 0$. There are computable numbers $Y_0 \geq 3$, $c_2, c_3 > 0$ and a finite set $A$ of algebraic numbers with this property. For every solution with $\lvert y\rvert \geq Y_0$ there are different indices $i, j, k$, a number $\alpha_0 \in A$ and integers $b_1, \dots, b_{r+1}$ with $\max_l\lvert b_l\rvert \leq c_3\log\lvert y\rvert$ such that the linear form
$$ \Lambda = \log\alpha_0 + b_1\log\alpha_1 + \dots + b_r\log\alpha_r + b_{r+1}\log(-1), \qquad \alpha_l = \frac{\sigma_j(\varepsilon_l)}{\sigma_k(\varepsilon_l)}, $$ {#eq:dsun-linear-form}
with principal logarithms, satisfies $0 < \lvert\Lambda\rvert \leq c_2\lvert y\rvert^{-n}$.
:::

Plan of the proof:

1. One factor $\beta_i$ is of size $\lvert y\rvert^{1-n}$, and all others are of size about $\lvert y\rvert$.
2. So all $\log\lvert\beta_l\rvert$ are $O(\log\lvert y\rvert)$, and the regulator matrix turns this into a bound for the exponents $b_l$.
3. Siegel's identity gives a number $\Gamma \neq 0$ of size $\lvert y\rvert^{-n}$ with $1 + \Gamma = \alpha_0\alpha_1^{b_1}\cdots\alpha_r^{b_r}$.
4. Its logarithm is $\Lambda$, up to a multiple of $2\pi i$ that we count in $b_{r+1}$.

::: proof
Let $\gamma = \min_{l\neq l'}\lvert\theta_l - \theta_{l'}\rvert$ and $M_0 = \lvert m\rvert^{1/n}$.

*Sizes.* Let $\lvert y\rvert \geq 2M_0/\gamma$, and let $i$ be an index with the smallest $\lvert\beta_i\rvert$. As in the proof of @thm:dsun-thue, $\lvert\beta_l\rvert \geq \gamma\lvert y\rvert/2$ for $l \neq i$, and $\lvert\beta_i\rvert \leq c_1\lvert y\rvert^{1-n}$ by @eq:dsun-small-factor. Moreover $\lvert x\rvert \leq \lvert\beta_i\rvert + \lvert\theta_i\rvert\lvert y\rvert$, so $\lvert\beta_l\rvert \leq c_5\lvert y\rvert$ for all $l$ with $c_5 = M_0 + 2\max_l\lvert\theta_l\rvert$. From $\lvert\beta_i\rvert = \lvert m\rvert/\prod_{l\neq i}\lvert\beta_l\rvert$ we get $\lvert\beta_i\rvert \geq \lvert m\rvert(c_5\lvert y\rvert)^{1-n}$. Hence $\bigl\lvert\log\lvert\beta_l\rvert\bigr\rvert \leq c_6\log\lvert y\rvert$ for all $l$, once $\lvert y\rvert$ is large.

*Exponents.* By @eq:dsun-beta-units, $\operatorname{Log}_K(\beta) - \operatorname{Log}_K(\mu) = \sum_lb_l\operatorname{Log}_K(\varepsilon_l)$ (@def:unth-log). Leave out one coordinate. The $r \times r$ matrix of the remaining coordinates of the $\operatorname{Log}_K(\varepsilon_l)$ has the determinant $\pm R_K \neq 0$ (@def:unth-regulator). Solving with its inverse bounds each $\lvert b_l\rvert$ by a fixed multiple of $\max_l\bigl\lvert\log\lvert\beta_l\rvert\bigr\rvert + \max_{\mu\in M}\lVert\operatorname{Log}_K(\mu)\rVert_\infty$. So $\max_{l\leq r}\lvert b_l\rvert \leq c_7\log\lvert y\rvert$ for large $\lvert y\rvert$.

*The small number.* Choose $j \neq k$ different from $i$. Divide @eq:dsun-siegel-identity by $(\theta_i - \theta_j)\beta_k$:
$$ \Gamma = \frac{(\theta_i - \theta_k)\beta_j}{(\theta_i - \theta_j)\beta_k} - 1 = \frac{(\theta_j - \theta_k)\beta_i}{(\theta_i - \theta_j)\beta_k} . $$ {#eq:dsun-gamma}
The right side is not $0$, because $\beta_i \neq 0$, and its absolute value is at most $c_8\lvert y\rvert^{-n}$ with $c_8 = 2c_1\lvert\theta_j - \theta_k\rvert/(\gamma\lvert\theta_i - \theta_j\rvert)$. By @eq:dsun-beta-units the left side is $\alpha_0\alpha_1^{b_1}\cdots\alpha_r^{b_r} - 1$ with
$$ \alpha_0 = \frac{(\theta_i - \theta_k)\,\sigma_j(\mu)}{(\theta_i - \theta_j)\,\sigma_k(\mu)} . $$
These numbers form a finite set $A$, as $\mu$, $i$, $j$, $k$ run through finite sets.

*The logarithm.* Let $\lvert y\rvert$ be so large that $\lvert\Gamma\rvert \leq \frac12$. Put $\Lambda = \log(1 + \Gamma)$ with the principal branch. Then $\lvert\Lambda\rvert \leq \sum_{s\geq1}\lvert\Gamma\rvert^s/s \leq 2\lvert\Gamma\rvert$, and $\Lambda \neq 0$ since $1 + \Gamma \neq 1$. The difference $\Lambda - \log\alpha_0 - \sum_lb_l\log\alpha_l$ is $2\pi i$ times an integer $t$. Each imaginary part in it is at most $\pi$ in absolute value, so $2\pi\lvert t\rvert \leq \pi(2 + rc_7\log\lvert y\rvert)$. With $\log(-1) = \pi i$ we put $b_{r+1} = 2t$. So $\lvert b_{r+1}\rvert \leq 2 + rc_7\log\lvert y\rvert$, and all claims hold with $c_2 = 2c_8$ and a suitable $c_3$.
:::

When all $\theta_l$ are real, as in the next section, we work with absolute values instead. Then all numbers are real and positive, the term $\log(-1)$ disappears, and Matveev's theorem applies.

## The bound

The next theorem rests on the theorem of Baker and Wüstholz (@thm:dbak-baker-wustholz), which Section 6.6 states without proof.

::: theorem thm:dsun-effective (An effective bound, from the stated bound of Section 6.6) {lean="none: rests on a lower bound for linear forms in logarithms that Mathlib does not have"}
Assume @thm:dbak-baker-wustholz. Let $F$ be an irreducible binary form of degree $n \geq 3$ with integer coefficients, and let $m \neq 0$. There is a number $Y$, computable from $F$ and $m$, such that every integer solution of $F(x, y) = m$ has $\max(\lvert x\rvert, \lvert y\rvert) \leq Y$.
:::

::: proof
We may assume that $F$ is monic. Let $(x, y)$ be a solution with $\lvert y\rvert \geq Y_0$, and take $\Lambda$ from @prop:dsun-to-logarithms. Leave out the terms with $\alpha_l = 1$ or $b_l = 0$. The other numbers are in the splitting field of $F(t, 1)$, of degree $d \leq n!$, and there are at most $r + 2 \leq n + 1$ of them. All coefficients are at most $B = \max(3, c_3\log\lvert y\rvert)$ in absolute value. As $\Lambda \neq 0$, @thm:dbak-baker-wustholz gives a computable $C$ with $\log\lvert\Lambda\rvert > -C\log B$. Here $C$ depends only on $n$ and on the heights of the finitely many numbers in $A$ and of the $\alpha_l$. Together with $\lvert\Lambda\rvert \leq c_2\lvert y\rvert^{-n}$ this gives
$$ n\log\lvert y\rvert < \log c_2 + C\log\max(3, c_3\log\lvert y\rvert) . $$
The left side grows like $\log\lvert y\rvert$, and the right side like $\log\log\lvert y\rvert$. So $\lvert y\rvert$ is bounded by a computable number. Then $\lvert x\rvert \leq \lvert m\rvert^{1/n} + \max_l\lvert\theta_l\rvert\lvert y\rvert$ is bounded, too.
:::

The theorem is due to Baker in 1968 [@baker1968]. Section 7.7 says that Thue's proof gives no bound for the solutions. Chapter 6 changes this: the unknown solution enters a linear form only through the exponents $b_l$, and a lower bound of the shape $e^{-C\log B}$ beats the upper bound $\lvert y\rvert^{-n}$, which is of the shape $e^{-cB}$. So the exponents are bounded, and with them the solution. The bound is huge, but Section 6.7 reduces it. The next section does this for one equation.

## An exponent below the degree

The bound $Y$ of the proof grows with $\lvert m\rvert$ a little faster than every fixed power of $\lvert m\rvert$, because the heights of the numbers $\alpha_0$ grow with $\log\lvert m\rvert$. Feldman sharpened the bounds for linear forms in such a way that a power of $\lvert m\rvert$ suffices [@feldman1971]. We state his bound and derive the corollary that Section 6.8 promised.

::: theorem thm:dsun-feldman (Feldman, stated) {lean="none: rests on a sharper lower bound for linear forms in logarithms that Mathlib does not have"}
Let $F$ be an irreducible binary form of degree $n \geq 3$ with integer coefficients. There are computable numbers $c, A > 0$, which depend only on $F$, such that for every integer $m \neq 0$ every solution of $F(x, y) = m$ has $\max(\lvert x\rvert, \lvert y\rvert) \leq c\lvert m\rvert^A$.
:::

::: corollary cor:dsun-effective-liouville (Feldman's exponent) {lean="none: rests on the stated theorem of Feldman"}
Assume @thm:dsun-feldman. Let $\alpha$ be a real algebraic number of degree $n \geq 3$. There are computable numbers $c > 0$ and $\kappa < n$, which depend on $\alpha$, such that
$$ \Bigl\lvert\alpha - \frac pq\Bigr\rvert > \frac c{q^\kappa} $$
for all integers $p$ and $q \geq 1$.
:::

::: proof
Let $F(x, y) = a_0(x - \alpha_1y)\cdots(x - \alpha_ny)$ be the minimal polynomial of $\alpha = \alpha_1$ made homogeneous, with coprime integer coefficients. Take $c$ and $A$ from @thm:dsun-feldman, and put $E = \lvert\alpha - p/q\rvert$. If $E \geq 1$, the claim holds for every $c \leq 1$. Let $E < 1$. Then $\lvert p/q - \alpha_l\rvert \leq \lvert\alpha\rvert + 1 + \lvert\alpha_l\rvert$, and the integer $m = F(p, q)$ is not $0$ and satisfies
$$ \lvert m\rvert = \lvert a_0\rvert q^n\prod_l\Bigl\lvert\frac pq - \alpha_l\Bigr\rvert \leq c'q^nE , \qquad c' = \lvert a_0\rvert\prod_{l\geq2}(\lvert\alpha\rvert + 1 + \lvert\alpha_l\rvert) . $$
As $(p, q)$ is a solution of $F(x, y) = m$, the theorem gives $q \leq c\lvert m\rvert^A \leq c(c'q^nE)^A$. So $E \geq c^{-1/A}c'^{-1}q^{1/A-n}$, and $\kappa = n - \frac1A$ works.
:::

The exponent $\kappa$ is barely below $n$, far from Thue's $\frac n2 + 1$. But Thue's exponent comes with no computable constant. In the refereed literature that we know, no computable constant is known for the exponents of Thue or of Roth for a general algebraic number of degree $n \geq 3$. As of 2026-12-25, a preprint of December 11, 2026 claims an effective form of Vojta's conjecture [@openai2026al]. It is not refereed. Our remark is that such an inequality, used on the line with the conjugates of $\alpha$ as marked points, would give a computable constant in Roth's theorem. For special numbers such as $\sqrt[3]2$, Section 10.4 gives a far better exponent with a constant.

::: check chk:dsun-effective
1. Check @eq:dsun-siegel-identity for $n = 3$ by expanding both sides.
2. In the proof of @prop:dsun-to-logarithms, why can $\Gamma$ not be $0$?
3. If the bound of @thm:dsun-feldman holds with $A = 100$ for $F = x^3 - 2y^3$, which exponent does @cor:dsun-effective-liouville give?
:::
