---
title: A curve with few lattice points
---

How many points with integer coordinates lie on the curve
$$ x^3 + x^2y - 2xy^2 - y^3 = 1 ? $$ {#eq:dsun-nine}
A search over the square $\lvert x\rvert, \lvert y\rvert \leq 400$ finds nine:
$$ (1, 0),\ (0, -1),\ (-1, 1),\ (-1, -1),\ (2, -1),\ (-1, 2),\ (5, 4),\ (4, -9),\ (-9, 5) . $$
The largest are $(4, -9)$ and $(-9, 5)$. @fig:dsun-cubic shows the curve with its nine points. A search cannot show that there are no more points far out. This chapter gives two ways to show it.

::: figure fig:dsun-cubic {fig=t8-dsun-cubic width=0.85}
The curve @eq:dsun-nine with its nine lattice points and its three asymptotes $x = \theta_iy$, where $\theta_1 = 1.2470$, $\theta_2 = -0.4450$ and $\theta_3 = -1.8019$ are the roots of $t^3 + t^2 - 2t - 1$. Far from the origin the curve is near one of the asymptotes.
:::

The left side of @eq:dsun-nine factors over the real numbers as $(x - \theta_1y)(x - \theta_2y)(x - \theta_3y)$. The numbers $\theta_k = 2\cos(2\pi k/7)$ generate the cubic field of discriminant $49$ of T2 (@ex:unth-real-cubic). Far out, one factor must be small, so $x/y$ is near some $\theta_i$. This is why the curve hugs its asymptotes.

A quadratic curve behaves differently. Pell's equation $x^2 - 2y^2 = 1$ has the solutions $(1, 0)$, $(3, 2)$, $(17, 12)$, $(99, 70)$, $(577, 408)$ and infinitely many more, one for each power of $3 + 2\sqrt2$ (@thm:pell-all-solutions). @fig:dsun-pell puts the two curves side by side.

::: figure fig:dsun-pell {fig=t8-dsun-pell width=0.9}
Left: the hyperbola $x^2 - 2y^2 = 1$ with its lattice points $(1, 0)$, $(3, 2)$, $(17, 12)$ and their mirror images. They go on for ever along the asymptotes. Right: the cubic curve @eq:dsun-nine on the same scale, where the lattice points stop at $(-9, 5)$ and $(4, -9)$.
:::

## The size of a factor

Why is degree $3$ different? On the hyperbola, $\lvert x - \sqrt2y\rvert = 1/\lvert x + \sqrt2y\rvert$, which is about $1/(2\sqrt2\lvert y\rvert)$. Every quadratic irrational has infinitely many fractions with an error of order $1/y^2$ (@thm:cfr-error). On the cubic curve two factors are of size about $\lvert y\rvert$, so the third is of size $1/y^2$. Then $\lvert\theta_i - x/y\rvert$ is of order $\lvert y\rvert^{-3}$. Liouville's bound for an algebraic number of degree $3$ (@prop:dsie-liouville) permits errors of exactly this order, so it gives nothing. An exponent below $3$ is needed, and Thue's theorem of Section 7.6 has one.

Let $F(x, y) = a_0x^n + a_1x^{n-1}y + \dots + a_ny^n$ be a binary form with integer coefficients. For an integer $m \neq 0$ the equation $F(x, y) = m$ in integers $x, y$ is a **Thue equation** when $F$ is irreducible over $\mathbb{Q}$ and of degree $n \geq 3$.

::: theorem thm:dsun-thue (Thue's theorem on equations) {lean="none: Mathlib has no approximation theorem for algebraic numbers beyond Liouville's"}
Let $F$ be a binary form of degree $n \geq 3$ with integer coefficients that is irreducible over $\mathbb{Q}$, and let $m \neq 0$ be an integer. Then the equation $F(x, y) = m$ has only finitely many solutions in integers $x, y$.
:::

Plan of the proof:

1. Factor $F$ over $\mathbb{C}$ and take the root $\alpha_i$ with the smallest factor.
2. The other factors are of size about $\lvert y\rvert$, so $\lvert x - \alpha_iy\rvert$ is of order $\lvert y\rvert^{1-n}$.
3. A root that is not real gives a bounded $y$ at once.
4. A real root gives a fraction $x/y$ that Thue's theorem forbids for large $\lvert y\rvert$.

::: proof
The coefficient $a_0$ is not $0$, since otherwise $y$ divides $F$. As $F$ is irreducible over $\mathbb{Q}$ and of degree $n \geq 2$, the polynomial $F(t, 1)$ is irreducible of degree $n$, and so its roots $\alpha_1, \dots, \alpha_n$ are simple. Thus
$$ F(x, y) = a_0(x - \alpha_1y)\cdots(x - \alpha_ny), $$
and $\gamma = \min_{i\neq j}\lvert\alpha_i - \alpha_j\rvert$ is positive. Put $M = (\lvert m\rvert/\lvert a_0\rvert)^{1/n}$.

*Solutions with $y = 0$.* Then $a_0x^n = m$, which has at most two solutions.

*The smallest factor.* Let $(x, y)$ be a solution with $y \neq 0$, and let $i$ be an index with the smallest $\lvert x - \alpha_iy\rvert$. The product of the $n$ factors is $\lvert m\rvert/\lvert a_0\rvert$, so the smallest is at most $M$. For $j \neq i$,
$$ \lvert x - \alpha_jy\rvert \geq \lvert\alpha_i - \alpha_j\rvert\lvert y\rvert - \lvert x - \alpha_iy\rvert \geq \gamma\lvert y\rvert - M . $$
Suppose that $\lvert y\rvert \geq 2M/\gamma$. Then each of the other $n - 1$ factors is at least $\gamma\lvert y\rvert/2$, and
$$ \lvert x - \alpha_iy\rvert \leq \frac{\lvert m\rvert}{\lvert a_0\rvert}\Bigl(\frac2{\gamma\lvert y\rvert}\Bigr)^{n-1} = \frac{c_1}{\lvert y\rvert^{n-1}} , \qquad c_1 = \frac{2^{n-1}\lvert m\rvert}{\lvert a_0\rvert\gamma^{n-1}} . $$ {#eq:dsun-small-factor}

*A root that is not real.* If $\alpha_i \notin \mathbb{R}$, then $\lvert x - \alpha_iy\rvert \geq \lvert\operatorname{Im}\alpha_i\rvert\lvert y\rvert$, since $x$ and $y$ are real. With @eq:dsun-small-factor this gives $\lvert y\rvert^n \leq c_1/\lvert\operatorname{Im}\alpha_i\rvert$.

*A real root.* Let $\alpha_i \in \mathbb{R}$. It has degree $n$, so it is irrational. Write $x/y = p/q$ in lowest terms with $q \geq 1$, so that $q \leq \lvert y\rvert$. Then @eq:dsun-small-factor gives
$$ \Bigl\lvert\alpha_i - \frac pq\Bigr\rvert \leq \frac{c_1}{\lvert y\rvert^n} \leq \frac{c_1}{q^n} . $$
Take $\varepsilon = \frac{n-2}4 > 0$ in @thm:dsie-thue, with the exponent $\kappa = \frac n2 + 1 + \varepsilon = \frac{3n+2}4$. For $n = 3$ this is $\kappa = \frac{11}4 < 3$, and $\kappa < n$ for every $n \geq 3$. If $q^{n-\kappa} > c_1$, then $\lvert\alpha_i - p/q\rvert < q^{-\kappa}$, and only finitely many fractions do this. The fractions with $q^{n-\kappa} \leq c_1$ and $\lvert\alpha_i - p/q\rvert \leq c_1$ are finite in number, too. So the fractions $x/y$ of the solutions lie in a finite set.

*Each fraction gives few solutions.* Fix a fraction $p/q$ in lowest terms. The solutions with $x/y = p/q$ are $(x, y) = (kp, kq)$ with an integer $k \neq 0$, and then $k^nF(p, q) = m$. Here $F(p, q) \neq 0$, as $F(t, 1)$ has no rational root. So at most two values of $k$ occur.

The solutions with $\lvert y\rvert < 2M/\gamma$ are finite in number, because $x$ then lies in a bounded set by the same estimate for the smallest factor. This proves the theorem.
:::

The proof is not effective: it gives no bound for the size of the solutions, because Thue's theorem on approximation gives no bound for the size of the exceptional fractions (@sec:dsie-ineffective). Section 10.2 removes this defect with the linear forms of Chapter 6.

## Reducible forms

What if $F$ is reducible, or of degree $1$ or $2$? Pell's equation shows that a quadratic form can have infinitely many solutions. The following proposition says exactly when this happens.

::: proposition prop:dsun-thue-condition (When a form takes a value infinitely often) {lean="none: Mathlib has no theorem on the integer values of binary forms"}
Let $F \neq 0$ be a binary form of positive degree with integer coefficients. The equation $F(x, y) = m$ has finitely many integer solutions for every integer $m \neq 0$, except in two cases:

1. $F$ is a constant times a power of a linear form;
2. $F$ is a constant times a power of an indefinite quadratic form that is irreducible over $\mathbb{Q}$.

In both cases there is an $m \neq 0$ with infinitely many solutions.
:::

::: proof
*The two cases.* In case 1 write $F = cL^k$ with $L = ax + by$ and $\gcd(a, b) = 1$, after we move the content of $L$ into $c$. Bézout's identity gives one solution of $L(x, y) = 1$, and with $(x, y)$ also $(x + tb, y - ta)$ is a solution, for every $t \in \mathbb{Z}$. So $F(x, y) = c$ has infinitely many solutions. In case 2 write $F = cQ^k$ with $Q = ax^2 + bxy + ey^2$ and $D = b^2 - 4ae > 0$ not a square. Then $a \neq 0$, since $Q$ is irreducible. Pell's equation $u^2 - Dv^2 = 1$ has infinitely many solutions (@thm:pell-existence, @thm:pell-all-solutions). Put $x = u - bv$ and $y = 2av$. Then
$$ Q(x, y) = a(u - bv)^2 + 2abv(u - bv) + 4a^2ev^2 = a(u^2 - Dv^2) = a . $$
Different $v$ give different $y$, so $F(x, y) = ca^k$ has infinitely many solutions.

*All other forms.* Factor $F = c\,G_1^{e_1}\cdots G_s^{e_s}$, where $c$ is an integer and the $G_j$ are irreducible primitive forms with integer coefficients, no two proportional (@thm:pring-gauss-lemma). For a solution of $F(x, y) = m$ each $G_j(x, y)$ is an integer that divides $m$. So it is $\pm$ a divisor of $m$, and it suffices to show that each system $G_j(x, y) = m_j$ ($j = 1, \dots, s$) with given $m_j \neq 0$ has finitely many solutions. We look at three cases.

- Some $G_j$ has degree at least $3$. Then @thm:dsun-thue applies to $G_j$.
- $s \geq 2$. Take two of the forms, $G$ and $H$, of degrees $d$ and $e$. They are coprime, so they have no common zero on the unit circle. By compactness there is a $\delta > 0$ with $\max(\lvert G(\cos\varphi, \sin\varphi)\rvert, \lvert H(\cos\varphi, \sin\varphi)\rvert) \geq \delta$ for all $\varphi$. Write $(x, y) = r(\cos\varphi, \sin\varphi)$. By homogeneity $r^d\delta \leq \lvert m_G\rvert$ or $r^e\delta \leq \lvert m_H\rvert$, so $r$ is bounded.
- $F = cG^k$ with one form $G$ of degree $2$ that is irreducible and not indefinite, so definite. Then $\lvert G(\cos\varphi, \sin\varphi)\rvert \geq \delta > 0$ on the circle, and again $r$ is bounded.

An irreducible quadratic form is definite or indefinite with a discriminant that is not a square, and a form of degree $1$ is linear. So the forms not covered are exactly the two cases.
:::

So a product $xy(x + y)$ of three different linear forms takes each value $m \neq 0$ only finitely often, while $(x - 2y)^3$ takes the value $1$ infinitely often. A definite form such as $x^2 + y^2$ takes each value finitely often, and so does $x^2(x^2 - 2y^2)$, of degree $4$.

::: example ex:dsun-nine (The nine solutions)
The equation @eq:dsun-nine has exactly the nine solutions listed above. The method of Section 10.3, with the fundamental units $\theta$ and $1 + \theta$ of @prop:unth-real-cubic, proves this, and the program of this chapter runs it. The bound and the reduction are the proof: they leave only a few pairs of exponents, and a short search over these finds the nine. The search over the square $\lvert x\rvert, \lvert y\rvert \leq 400$ shows only that no other small solution exists. The equation is the case $n = 0$ of the family $x^3 - (n - 1)x^2y - (n + 2)xy^2 - y^3$ of Thomas, whose paper lists the nine solutions [@thomas1990].
:::

The nine solutions come in three groups of three. The substitution $(x, y) \mapsto (y, -x - y)$ has order $3$ and does not change the left side of @eq:dsun-nine. It maps $(1, 0) \mapsto (0, -1) \mapsto (-1, 1)$, $(-1, -1) \mapsto (-1, 2) \mapsto (2, -1)$ and $(5, 4) \mapsto (4, -9) \mapsto (-9, 5)$. It comes from the automorphism $\theta \mapsto \theta^2 - 2$ of the field, which permutes the three roots (@ex:unth-real-cubic).

::: check chk:dsun-opening
1. Check that $(5, 4)$ and $(-9, 5)$ solve @eq:dsun-nine.
2. Which exponent of Thue's theorem does the proof of @thm:dsun-thue use for $n = 4$? Is it below $4$?
3. Does $(x + y)^2(2x + 3y)$ take some value $m \neq 0$ infinitely often? Say which case of the proof of @prop:dsun-thue-condition applies.
:::
