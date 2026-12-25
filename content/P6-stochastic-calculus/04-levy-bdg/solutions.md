---
title: Solutions
---

## Check yourself

::: answer chk:bdg-opening
1. The bracket is $\int_0^t H_s^2 \, ds$. It is $t$ for $t \le 1$ and $1 + 4 (t - 1)$ for $t > 1$.
2. Here $\langle B \rangle_1 = 1$, so the left side of @eq:bdg-two is $1$ and the right side is $4$. The value $1.8319$ lies between them.
:::

::: answer chk:bdg-levy
1. For a fixed $\theta$, $M$ is a continuous martingale with $\langle M \rangle_t = (\cos^2 \theta + \sin^2 \theta) \, t = t$, so it is a Brownian motion by @thm:bdg-levy. For $\theta = B^1_1$ the process is not adapted, since $M_t$ depends on $B^1_1$ for $t < 1$, and the theorem does not apply. It is not a Brownian motion: with $X = B^1_1$, $\mathbb{E} M_1^2 = \mathbb{E} X^2 \cos^2 X + \mathbb{E} \sin^2 X = 1 - 2 e^{-2} = 0.7293$, not $1$.
2. No. $M_t$ depends on $B_{2t}$, which is not $\mathcal{F}_t$-measurable, so $M$ is not adapted. It is a Brownian motion for its own filtration $(\mathcal{F}_{2t})$.
:::

::: answer chk:bdg-dds
1. $\langle M \rangle_t = 2t$, so $\tau_s = s/2$ and $W_s = M_{s/2} = \sqrt2 \, B_{s/2}$.
2. $\langle M \rangle_\infty = 1 < \infty$, so $M_t$ converges. Indeed $M_t = B_{t \wedge 1}$, and the limit is $B_1$.
:::

::: answer chk:bdg-conformal
1. $f'(z) = 2z$, so $A_t = 4 \int_0^t \lvert Z_s \rvert^2 \, ds$. It is strictly increasing: $Z$ from $1$ never hits $0$, since points are polar (@prop:itof-polar), so $\lvert Z_s \rvert^2 > 0$ for all $s$.
2. The exit point is $2 + 3C$ with $C$ standard Cauchy. So the probability is $\mathbb{P}(-1 \le C \le 1) = \frac{2}{\pi} \arctan 1 = \frac12$.
:::

::: answer chk:bdg-inequalities
1. Before $\tau$ the path stays in $(-1, 1)$, and $\lvert B_\tau \rvert = 1$, so $M^*_\tau = 1$. Since $\langle B \rangle_\tau = \tau$, @eq:bdg-bdg gives $c_p \, \mathbb{E} \tau^{p/2} \le 1 \le C_p \, \mathbb{E} \tau^{p/2}$. So $1/C_p \le \mathbb{E} \tau^{p/2} \le 1/c_p$, and in particular all moments of $\tau$ are finite.
2. If $\mathbb{E} X^p = \infty$, the inequality $2^{-p} \mathbb{E} X^p \le \delta^2 \mathbb{E} X^p + \delta^{-p} \mathbb{E} Y^p$ reads $\infty \le \infty$, and the subtraction is not allowed. The first step makes $X$ bounded, so $\mathbb{E} X^p < \infty$.
:::

::: answer chk:bdg-consequences
1. Yes. $\langle M \rangle_\infty = \int_0^\infty e^{-2s} \, ds = \frac12$, so $\mathbb{E} \langle M \rangle_\infty^{1/2} = 1/\sqrt2 < \infty$, and @cor:bdg-martingale-criterion applies. Here even $\mathbb{E} \langle M \rangle_\infty < \infty$, so $M \in \mathbb{H}^2$.
2. By scaling, $\sup_{s \le 9} \lvert B_s \rvert$ has the law of $3 B^*_1$, so the mean is $3 \sqrt{\pi/2} = 3.7599$.
:::

## Exercises

::: solution exr:bdg-sgn-pair
$Y$ is a continuous local martingale with $Y_0 = 0$ and $\langle Y \rangle_t = \int_0^t \operatorname{sgn}(B_s)^2 \, ds = t$, so it is a Brownian motion by @thm:bdg-levy. By @prop:itoi-stopping, $\langle B, Y \rangle_t = \int_0^t \operatorname{sgn}(B_s) \, ds$. For $s > 0$, $\mathbb{P}(B_s > 0) = \frac12$, so $\mathbb{E} \operatorname{sgn}(B_s) = 0$, and Fubini's theorem (@thm:fub-fubini) gives $\mathbb{E} \langle B, Y \rangle_t = 0$. But $t \mapsto \langle B, Y \rangle_t$ has the derivative $\pm 1$ at almost every $t$, so it is not $0$ on any interval. For a Brownian motion $(X^1, X^2)$ in $\mathbb{R}^2$ the product $X^1 X^2$ is a martingale, since the components are independent, so $\langle X^1, X^2 \rangle = 0$. Hence $(B, Y)$ is not a Brownian motion in $\mathbb{R}^2$, although each component is one.
:::

::: solution exr:bdg-sum
$X$ and $Y$ are continuous martingales from $0$. By the bilinearity of the bracket and $\langle B^1, B^2 \rangle = 0$,
$$ \langle X \rangle_t = \tfrac12 (t + t) = t , \qquad \langle Y \rangle_t = t , \qquad \langle X, Y \rangle_t = \tfrac12 (\langle B^1 \rangle_t - \langle B^2 \rangle_t) = 0 . $$
By @thm:bdg-levy with $d = 2$, $(X, Y)$ is a Brownian motion in $\mathbb{R}^2$. In particular $X$ and $Y$ are independent Brownian motions.
:::

::: solution exr:bdg-exp-clock
$\langle M \rangle_t = \int_0^t e^{2s} \, ds = (e^{2t} - 1)/2$, which tends to $\infty$. Its inverse is $\tau_s = \frac12 \log(1 + 2s)$. By @thm:bdg-dds, $W_s = M_{\tau_s}$ is a Brownian motion and $M_t = W_{(e^{2t} - 1)/2}$. Since the clock is not random, $M_t$ is normal with mean $0$ and variance $(e^{2t} - 1)/2$.
:::

::: solution exr:bdg-sup-four
By @cor:ctm-maximum, $\sup_{s \le 1} B_s$ has the law of $\lvert B_1 \rvert$, with mean $\sqrt{2/\pi}$. By @thm:brown-invariance, $(B_{4s})_s$ has the law of $(2 B_s)_s$, so $\sup_{s \le 4} B_s$ has the law of $2 \sup_{s \le 1} B_s$, with mean $2 \sqrt{2/\pi} = 1.5958$. The sample mean $1.6029$ differs from it by $0.0071$, which is $1.9$ standard errors. This is consistent, if a little large.
:::

::: solution exr:bdg-bracket-square
$\langle M \rangle_\infty = \infty$, so @thm:bdg-dds gives a Brownian motion $W$ with $M_t = W_{\langle M \rangle_t} = W_{t^2}$. The time $t^2$ is not random, so $M_t$ is normal with mean $0$ and variance $t^2$. More: $M$ has the law of $(W_{t^2})_t$, a Gaussian process with independent increments. The integral $\int_0^t \sqrt{2s} \, dB_s$ has the bracket $\int_0^t 2s \, ds = t^2$.
:::

::: solution exr:bdg-rotation
1. The components $X^i = \sum_k Q_{ik} B^k$ are continuous martingales from $0$, with $\langle X^i, X^j \rangle_t = \sum_{k, l} Q_{ik} Q_{jl} \langle B^k, B^l \rangle_t = \sum_k Q_{ik} Q_{jk} \, t = (Q Q^\top)_{ij} \, t = \delta_{ij} t$. @thm:bdg-levy gives the claim.
2. The entries of an orthogonal matrix lie in $[-1, 1]$, so the integrands are bounded and each $X^i$ is a continuous martingale from $0$. By @prop:itoi-stopping and $\langle B^k, B^l \rangle_t = \delta_{kl} t$,
$$ \langle X^i, X^j \rangle_t = \sum_k \int_0^t O^{ik}_s O^{jk}_s \, ds = \int_0^t (O_s O_s^\top)_{ij} \, ds = \delta_{ij} t . $$
So $X$ is a Brownian motion in $\mathbb{R}^d$ by @thm:bdg-levy.
3. By part 2, $X$ is a Brownian motion. It is not $B$: $X^1 - B^1 = \int (\cos B^1_s - 1) \, dB^1_s - \int \sin B^1_s \, dB^2_s$ has the bracket $\int_0^t 2 (1 - \cos B^1_s) \, ds$, which is positive for $t > 0$, since $B^1_s \ne 0$ for almost every $s$.
:::

::: solution exr:bdg-cauchy-map
1. $f$ is a quotient of polynomials whose denominator vanishes only at $-i$, so it is analytic on $H$. For $z \in H$, $\lvert z - i \rvert < \lvert z + i \rvert$, since $z$ is closer to $i$ than to $-i$; so $f(z) \in D$. The inverse map is $g(w) = i (1 + w)/(1 - w)$, and $\operatorname{Im} g(w) = (1 - \lvert w \rvert^2)/\lvert 1 - w \rvert^2 > 0$ for $w \in D$. So $f$ maps $H$ one to one onto $D$, and $f(i) = 0$. For real $x$, $\lvert x - i \rvert = \lvert x + i \rvert$, so $\lvert f(x) \rvert = 1$, and $f(x) \ne 1$. Every $w \ne 1$ on the circle is $f(g(w))$ with $g(w)$ real.
2. Let $u + iv = f$. The proof of @thm:bdg-conformal, with Itô's formula applied up to the exit times of $\{\operatorname{Im} z > 1/n\}$ and $n \to \infty$, shows that $u(Z_{t \wedge T})$ and $v(Z_{t \wedge T})$ are continuous local martingales with the brackets $A_{t \wedge T}$ and the covariation $0$. Here $f'(z) = 2i/(z + i)^2$ and $\lvert z + i \rvert \ge 1$ on $H$, so $\lvert f' \rvert \le 2$ and $A_T \le 4T < \infty$. The clock runs out, and the construction of @exr:bdg-finite-clock, with a Brownian motion $\beta$ in $\mathbb{R}^2$ independent of $\mathcal{F}_\infty$, gives a complex Brownian motion $W$ from $0$ with $f(Z_{t \wedge T}) = W_{A_{t \wedge T}}$. The clock $A$ is continuous and strictly increasing on $[0, T]$, since $f' \ne 0$, so every $s \le A_T$ equals $A_t$ for one $t \le T$. For $s < A_T$, $W_s = f(Z_t) \in D$, and $W_{A_T} = f(Z_T)$ lies on the circle. So $A_T$ is the exit time of $D$ by $W$, and $f(Z_T)$ is the exit point. For an orthogonal matrix $Q$, $QW$ is a Brownian motion from $0$ with the same exit time (@prop:bmc-rotation), so the law of the exit point is invariant under rotations. The only such law on the circle is the uniform law.
3. Write the exit point of $D$ as $e^{i \Theta}$ with $\Theta$ uniform on $(0, 2 \pi)$. Then
$$ Z_T = g(e^{i \Theta}) = i \, \frac{e^{-i \Theta/2} + e^{i \Theta/2}}{e^{-i \Theta/2} - e^{i \Theta/2}} = - \cot(\Theta/2) , $$
with $\varphi = \Theta/2$ uniform on $(0, \pi)$. The map $\varphi \mapsto -\cot \varphi$ increases from $-\infty$ to $\infty$, with the derivative $1/\sin^2 \varphi = 1 + \cot^2 \varphi$. So $Z_T$ has the density $\frac{1}{\pi} \cdot \frac{1}{1 + x^2}$.
:::

::: solution exr:bdg-p-two
First let $N = M^\tau$ be bounded with a bounded bracket. Then $N$ is a martingale bounded in $L^2$, and @prop:qvs-h2-bracket gives $\mathbb{E} N_\infty^2 = \mathbb{E} \langle N \rangle_\infty = \mathbb{E} \langle M \rangle_\tau$. Doob's inequality @eq:ctm-doob-lp with $p = 2$ gives $\mathbb{E} (M^*_\tau)^2 = \mathbb{E} \sup_t N_t^2 \le 4 \, \mathbb{E} N_\infty^2 = 4 \, \mathbb{E} \langle M \rangle_\tau$. Since $\lvert N_\infty \rvert \le M^*_\tau$, also $\mathbb{E} \langle M \rangle_\tau = \mathbb{E} N_\infty^2 \le \mathbb{E} (M^*_\tau)^2$. For general $M$, let $T_n = \inf\{t : \lvert M_t \rvert \ge n \text{ or } \langle M \rangle_t \ge n\}$, apply the bounded case to $\tau \wedge T_n$, and let $n \to \infty$ with monotone convergence (@thm:mct-monotone).
:::

::: solution exr:bdg-lil
By @thm:bdg-dds, $M_t = W_{\langle M \rangle_t}$ for a Brownian motion $W$. Put $h(u) = W_u / \sqrt{2 u \log \log u}$ for $u > e$. The map $t \mapsto \langle M \rangle_t$ is continuous and increasing, and it tends to $\infty$, so it takes every value $u$ beyond some point. Hence $\limsup_{t \to \infty} h(\langle M \rangle_t) = \limsup_{u \to \infty} h(u) = 1$ by @thm:bpth-lil. For $M_t = \int_0^t e^s \, dB_s$, $\langle M \rangle_t = (e^{2t} - 1)/2$, and $2 \langle M \rangle_t \log \log \langle M \rangle_t$ behaves like $e^{2t} \log t$. So $\limsup_{t \to \infty} M_t / (e^t \sqrt{\log t}) = 1$.
:::

::: solution exr:bdg-sup-abs-t
By @thm:brown-invariance, $(B_{ts})_{s \ge 0}$ has the law of $(\sqrt t B_s)_{s \ge 0}$. So $\sup_{s \le t} \lvert B_s \rvert$ has the law of $\sqrt t \, B^*_1$, and its mean is $\sqrt t \sqrt{\pi/2} = \sqrt{\pi t/2}$ by @prop:bdg-sup-abs.
:::

::: solution exr:bdg-poisson
The paths of $N$ are step functions with jumps of size $1$, and $N$ jumps in $[0, 1]$ with the probability $1 - e^{-1}$. So the paths of $M$ are not continuous. Also $M_1 = N_1 - 1$ takes values in $\{-1, 0, 1, 2, \dots\}$, with $\mathbb{P}(M_1 = -1) = e^{-1}$, so it is not normal. The hypothesis of @thm:bdg-levy that fails is continuity. With jumps, the bracket that makes $M^2 - \langle M \rangle$ a martingale is not the limit of the sums of squares, which is $N_t$ (@prop:qvs-poisson-brackets).
:::

::: solution exr:bdg-integral-ui
1. Since $\int_0^\infty H_s^2 \, ds < \infty$ almost surely, $M$ is a continuous local martingale with $M_0 = 0$ and $\langle M \rangle_\infty = \int_0^\infty H_s^2 \, ds$. @cor:bdg-martingale-criterion applies.
2. $H$ is left-continuous and adapted, so progressive, and $M_t = B_{t \wedge \xi}$ with $\langle M \rangle_\infty = \xi$. Then
$$ \mathbb{E} \xi^{1/2} = \int_0^\infty \mathbb{P}(\xi^{1/2} > y) \, dy = 1 + \int_1^\infty y^{-3/2} \, dy = 3 , \qquad \mathbb{E} \xi = 1 + \int_1^\infty x^{-3/4} \, dx = \infty . $$
By part 1, $M$ is uniformly integrable, and by @prop:qvs-h2-bracket it is not bounded in $L^2$.
:::

::: solution exr:bdg-upper-constant
1. For $p \ge 2$ the function $\lvert x \rvert^p$ has the derivatives $p \lvert x \rvert^{p-1} \operatorname{sgn}(x)$ and $p (p - 1) \lvert x \rvert^{p-2}$, both continuous; at $0$ the first is $0$ for any value of $\operatorname{sgn}(0)$. If $\lvert M \rvert \le c$ and $\langle M \rangle_\infty \le c$, the integrand of the stochastic integral is at most $p c^{p-1}$, so the integral is in $\mathbb{H}^2$ by @prop:qvs-h2-bracket and has mean $0$ at every time. Letting $t \to \infty$ with bounded convergence gives $\mathbb{E} \lvert M_\infty \rvert^p = \frac{p (p - 1)}{2} \mathbb{E} \int_0^\infty \lvert M_s \rvert^{p-2} \, d\langle M \rangle_s \le \frac{p (p - 1)}{2} \mathbb{E} [X^{p-2} Y^2]$. Hölder's inequality gives $\mathbb{E} [X^{p-2} Y^2] \le (\mathbb{E} X^p)^{1 - 2/p} (\mathbb{E} Y^p)^{2/p}$; for $p = 2$ it is not needed. The division by $(\mathbb{E} X^p)^{1 - 2/p}$ uses $\mathbb{E} X^p < \infty$, which holds since $X \le c$; if $\mathbb{E} X^p = 0$ there is nothing to prove. For general $M$ and $\tau$, apply the bounded case to $M^{\tau \wedge T_n}$ with $T_n$ as in the proof of @thm:bdg-bdg, and let $n \to \infty$ with monotone convergence.
2. $K_4 = (4/3)^4 \cdot 6 = 1536/81 = 18.963$, and $K_4^2 = 359.6$. The proof of @thm:bdg-bdg gives $C_4 = 32768$, about $91$ times larger. For $M = B$ and $\tau = 1$ the ratio of the two sides is $5.9337$, so the best constant for $p = 4$ lies between $5.9337$ and $359.6$.
:::

::: solution exr:bdg-finite-clock
Put $\rho = \langle M \rangle_\infty$, and let $\tau_s = \inf\{t : \langle M \rangle_t > s\}$, with $\inf \emptyset = \infty$. Then $\tau_s = \infty$ exactly when $\rho \le s$. By @cor:bdg-dds-convergence, $M_\infty$ exists on $\{\rho < \infty\}$; put $M_{\tau_s} = M_\infty$ when $\tau_s = \infty$.

The event $\{\rho \le s\} = \{\tau_s = \infty\}$ lies in $\mathcal{F}_{\tau_s}$, so $\rho$ is a stopping time for $(\mathcal{G}_s)$. The increment $\beta_s - \beta_r$ is independent of $\mathcal{F}_\infty \vee \sigma(\beta_u : u \le r)$, which contains $\mathcal{G}_r$, so $\beta$ is a $(\mathcal{G}_s)$ Brownian motion.

Write $W = U + V$ with $U_s = M_{\tau_s}$ and $V_s = \beta_s - \beta_{s \wedge \rho}$. The process $U$ is continuous: on $[0, \rho)$ by the proof of @thm:bdg-dds, and at $\rho$ because $M_{\tau_s} \to M_\infty$ as $s \uparrow \rho$, by @lem:bdg-constancy if $\langle M \rangle$ reaches $\rho$ at a finite time. For fixed $s$, $M^{\tau_s}$ has the bracket $\langle M \rangle_{\tau_s} \le s$, so it is bounded in $L^2$, and optional stopping between $\tau_r \le \tau_s$ gives that $U$ and $U_s^2 - s \wedge \rho$ are $(\mathcal{G}_s)$ martingales. The process $V$ is a stopped Brownian motion subtracted from a Brownian motion, a continuous martingale with the bracket $s - s \wedge \rho$. Since $U = U^\rho$ and $V^\rho = 0$, $\langle U, V \rangle = \langle U, V \rangle^\rho = \langle U, V^\rho \rangle = 0$. So $W$ is a continuous local martingale with $\langle W \rangle_s = s \wedge \rho + (s - s \wedge \rho) = s$, and @thm:bdg-levy shows that $W$ is a Brownian motion. The case of two martingales, as in part 3 of @thm:bdg-dds, works in the same way with a Brownian motion $\beta$ in $\mathbb{R}^2$.
:::

::: solution exr:bdg-cosh
1. $\cosh(\theta B_t) e^{-\theta^2 t/2} = \frac12 \mathcal{E}(\theta B)_t + \frac12 \mathcal{E}(-\theta B)_t$, a sum of two martingales (@prop:itof-exp-bm).
2. Let $N_t$ be this martingale at $t \wedge \tau$. Then $0 < N_t \le \cosh \theta$, and $\tau < \infty$ almost surely, with $N_t \to \cosh(\theta) \, e^{-\theta^2 \tau/2}$ since $\lvert B_\tau \rvert = 1$. Bounded convergence gives $1 = \mathbb{E} N_0 = \cosh(\theta) \, \mathbb{E} \, e^{-\theta^2 \tau/2}$. With $\theta = \sqrt{2 \lambda}$ this is the claim.
3. $\cosh \sqrt{2 \lambda} = 1 + \lambda + \frac16 \lambda^2 + O(\lambda^3)$, so $1/\cosh \sqrt{2 \lambda} = 1 - \lambda + \frac56 \lambda^2 + O(\lambda^3)$. The mean $\mathbb{E} e^{-\lambda \tau}$ has the derivatives $-\mathbb{E} \tau e^{-\lambda \tau}$ and $\mathbb{E} \tau^2 e^{-\lambda \tau}$ for $\lambda > 0$, which tend to $-\mathbb{E} \tau$ and $\mathbb{E} \tau^2$ as $\lambda \downarrow 0$ by monotone convergence. Matching the coefficients gives $\mathbb{E} \tau = 1$ and $\mathbb{E} \tau^2 = 2 \cdot \frac56 = \frac53$.
:::

::: solution exr:bdg-knight
Let $c = \sum_k \int_0^\infty f_k(s)^2 \, ds$ and $L_t = \sum_k \int_0^t f_k(\langle M^k \rangle_u) \, dM^k_u$. Since the covariations vanish, the substitution $s = \langle M^k \rangle_u$ gives
$$ \langle L \rangle_t = \sum_k \int_0^t f_k(\langle M^k \rangle_u)^2 \, d\langle M^k \rangle_u = \sum_k \int_0^{\langle M^k \rangle_t} f_k(s)^2 \, ds \le c . $$
So $Z = \exp(i L + \frac12 \langle L \rangle)$ is a continuous local martingale with $\lvert Z \rvert \le e^{c/2}$, a bounded martingale with $\mathbb{E} Z_\infty = 1$. As $t \to \infty$, $\langle L \rangle_t \to c$, since each $\langle M^k \rangle_t \to \infty$. For $f_k = \mathbf{1}_{(a, b]}$, $\langle M^k \rangle_u \le b$ exactly when $u \le \tau^k_b$, so
$$ \int_0^\infty \mathbf{1}_{\{a < \langle M^k \rangle_u \le b\}} \, dM^k_u = M^k_{\tau^k_b} - M^k_{\tau^k_a} = W^k_b - W^k_a . $$
By linearity $L_\infty = \sum_k \int f_k \, dW^k$, and $\mathbb{E} Z_\infty = 1$ gives $\mathbb{E} \exp(i \sum_k \int f_k \, dW^k) = e^{-c/2}$. This is the joint characteristic function of the increments of $d$ independent Brownian motions over any finite set of intervals. By @prop:chf-vector-uniqueness the increments of $(W^1, \dots, W^d)$ have the same joint law, so $W^1, \dots, W^d$ are independent Brownian motions.
:::

::: solution exr:bdg-grid-bias
The test `TestGridBias` of `examples/P6/maxima` does this with `SupSample` and the seeds $48$, $49$ and $50$.

| $n$ | grid mean | standard error | bias | standard error | $0.5826/\sqrt{n}$ |
| --- | --- | --- | --- | --- | --- |
| $100$ | $1.1969$ | $0.0081$ | $0.0562$ | $0.0005$ | $0.0583$ |
| $1000$ | $1.2456$ | $0.0083$ | $0.0183$ | $0.0001$ | $0.0184$ |
| $10000$ | $1.2492$ | $0.0081$ | $0.0058$ | $< 0.00005$ | $0.0058$ |

The grid means fall short of $\sqrt{\pi/2} = 1.2533$ by $0.0564$, $0.0077$ and $0.0041$. Only the first gap is larger than the standard error. The differences on the same paths measure the bias much better, and it agrees with $0.5826/\sqrt{n}$ within $4$ percent. The grid maximum and the true maximum of one path differ by a small amount with a small spread, while each of them varies by about $0.5$ from path to path. So the difference has a far smaller variance than either maximum. With $n = 100$ the grid maximum misses $4.5$ percent of the mean.
:::

::: solution exr:bdg-gaussian-lean
With $b = 1/(2t)$, `integral_gaussian` gives $\int e^{-b x^2} \, dx = \sqrt{\pi/b} = \sqrt{2 \pi t}$. The proof rewrites the integrand in this form and then simplifies $\pi / (1/(2t))$. Divided by $\sqrt{2 \pi t}$, the identity says that the normal density with variance $t$, the law of $B_t$, has total mass $1$.

```lean
import Mathlib

example (t : ℝ) (ht : 0 < t) :
    ∫ x : ℝ, Real.exp (-x ^ 2 / (2 * t)) = Real.sqrt (2 * Real.pi * t) := by
  have h := integral_gaussian (1 / (2 * t))
  have e : (fun x : ℝ => Real.exp (-x ^ 2 / (2 * t))) =
      fun x => Real.exp (-(1 / (2 * t)) * x ^ 2) := by
    funext x; congr 1; field_simp
  rw [e, h]; congr 1; field_simp
```

The code was checked with Lean 4.36.0 and Mathlib.
:::
