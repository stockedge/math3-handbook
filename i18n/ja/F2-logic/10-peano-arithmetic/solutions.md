---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:pa-two-kinds
1. サクセサーは $\mathbb{N}$ で単射的であり、$\infty$ をそれ自体にマップするため、単射的であり、$0$ は値ではありません。帰納公理は失敗します。$\mathbb{N}$ には $0$ が含まれており、$s$ の下で閉じられますが、$\infty$ が欠落します。
2. 文は$\bigl( (0 = 0 \vee \exists y \, (0 = S(y))) \wedge \forall x \, (\varphi(x) \to \varphi(S(x))) \bigr) \to \forall x \, \varphi(x)$です。 $\mathfrak{N}$ では、その結論が正しいため、真実です。つまり、各 $n$ は、$0$ または $m + 1$ です。
3. パラメータ $\bar{b}$ を使用すると、文 $\mathrm{I}_\varphi$ は $\forall \bar{y}$ で始まり、$\mathfrak{N}$ で真となるため、$\bar{b}$ の各選択肢の $\mathfrak{M}$ で成立します。 $\varphi(x, \bar{b})$ がセット $A$ を定義した場合、それは $0$ で保持され、$x$ から $S(x)$ に渡されるため、$\mathrm{I}_\varphi$ はそれを $c$ で保持します。
:::

::: answer chk:pa-axioms
1. Q5 までは $\bar{1} + \bar{1} = \bar{1} + S(0) = S(\bar{1} + 0)$、Q4 までは $S(\bar{1} + 0) = S(\bar{1}) = \bar{2}$。
2. $S(-1) = 0$ のため、Q1 は失敗します。 Q8 は順序を与えません。$x + S(z) = y$ は、すべての $x$ および $y$ に対して $\mathbb{Z}$ の解 $z = y - x - 1$ を持っているため、Q8 は各ペアで $x < y$ を真にします。
3. $\mathrm{I}_\varphi$は$\forall y \, \bigl( (y + 0 = 0 + y \wedge \forall x \, (y + x = x + y \to y + S(x) = S(x) + y)) \to \forall x \, (y + x = x + y) \bigr)$です。モデル内の固定 $y$ の場合、$y$ と交換する $x$ のセットについて話します。
:::

::: answer chk:pa-proves
1. $\varphi(x)$ の公理 $\mathrm{I}_\varphi$ は、パラメーターなしで $0 + x = x$ に等しい。
2. $x \neq 0 \wedge \forall d < S(x) \; \bigl( (\exists w < S(x) \; (d \cdot w = x) \wedge d \neq \bar{1}) \to \exists v < d \; (d = v + v) \bigr)$。
3. $\forall x$ は制限されていないため、制限はありません。 $\mathfrak{N}$ ではそうです。商 $q$ は $q \leq x$ を満たすため、$\mathsf{PA}$ は @prop:pa-division によって証明されます。
:::

::: answer chk:pa-nonstandard
1. $c \neq 0$、つまり Q3 までに $c = S(d)$、そして $d = c - \bar{1}$。 $d$ が標準であれば、$c = S(d)$ も標準となります。したがって、標準外の要素はまったくありません。
2. $a = \bar{m}$ と $b = \bar{n}$ の場合、$a + b = \overline{m + n}$ by @prop:pa-numerals。
3. いいえ、Q7 の $c \cdot c = c \cdot (c - \bar{1}) + c$、$c \cdot (c - \bar{1}) \geq c - \bar{1}$ は規格外です。したがって、@thm:pa-order-type の証明のように、$c \cdot c$ は $c$ よりも標準外の距離にあります。
:::

::: answer chk:pa-overspill
1. $\varphi(x)$ を $x \cdot x < d$ とし、パラメータ $d$ を指定します。標準の $n$ の場合、$\bar{n} \cdot \bar{n} = \overline{n^2}$ が標準であるため、$d$ の下にあります。オーバースピルにより、$\varphi[c]$ は一部の非標準 $c$ に当てはまります。
2. $y \neq 0$ がない場合、各 $z$ が $0$ を分割するため、証人 $y = 0$ は各 $x$ に対して機能します。そうすれば、$d = 0$ は規格外ではなくなります。
3. 偶数要素は $\exists y \, (x = y + y)$ によって定義されます。標準偶数要素のセットは定義できません。$\psi$ がそれを定義した場合、@prop:pa-standard-not-definable に対して $\psi(x) \vee \exists y \, (x = S(y) \wedge \psi(y))$ が標準部分を定義します。
:::

::: answer chk:pa-presburger
1. はい: $\exists z \, (x = z + z + z + S(0))$。
2. いいえ。素数が $N$ から周期 $p$ まで周期的だった場合は、素数 $q \geq N$ を取得します。その場合、$q + p$、$q + 2p$、$\dots$ はすべて素数になります。しかし、$q + qp = q(1 + p)$ は素数ではありません。
3. $n^2 + p < (n + 1)^2$ を取得するには、$n \geq p$ のときに成立する $p < 2n + 1$ が必要です。
:::

::: answer chk:pa-independent
1. $35 = 2^5 + 2 + 1 = 2^{2^2 + 1} + 2 + 1$。つまり、$\beta_2(35) = 3^{3^3 + 1} + 3 + 1 = 3^{28} + 4 = 22\,876\,792\,454\,965$。
2. $2 = 2^1$ は $3$ になるので、$g_1 = 2$ になります。基本 $3$ では、$2$ は数字なので、$g_2 = 1$ と $g_3 = 0$ になります。
3. @cor:henk-strong-completeness、$\mathsf{PA} \not\models$による文。したがって、$\mathsf{PA}$ の一部のモデルはその否定を満たします。そのモデルでは、ある要素からのグッドスタイン数列は $0$ に到達しません。
:::

## 演習

::: solution exr:pa-numerals
1. Q5 で $\bar{2} + \bar{2} = S(\bar{2} + \bar{1})$、Q5 で $\bar{2} + \bar{1} = S(\bar{2} + 0)$、Q4 で $\bar{2} + 0 = \bar{2}$。つまり、$\bar{2} + \bar{2} = S(S(\bar{2})) = \bar{4}$。次にQ7で$\bar{2} \cdot \bar{2} = \bar{2} \cdot \bar{1} + \bar{2}$、Q7で$\bar{2} \cdot \bar{1} = \bar{2} \cdot 0 + \bar{2}$、Q6で$\bar{2} \cdot 0 = 0$、Q5とQ4で$0 + \bar{2} = \bar{2}$が2回。つまり$\bar{2} \cdot \bar{2} = \bar{2} + \bar{2} = \bar{4}$。
2. $S(0) = S(\bar{2})$ の場合、Q1 に対して Q2 までに $0 = \bar{2} = S(\bar{1})$ になります。
3. $z = \bar{1}$ の場合: Q5 による $\bar{1} + S(\bar{1}) = S(\bar{1} + \bar{1}) = S(\bar{2}) = \bar{3}$ と @chk:pa-axioms の計算。 Q8までに、$\bar{1} < \bar{3}$。
:::

::: solution exr:pa-bounded
1. 1 つ目と 2 つ目は制限されています。2 つ目は $\forall y < x \; (y + y < x + x)$ です。 3 番目は、バインドされた $y$ がバインドされた変数であるため、そうではありません。 4番目はそうではありません。
2. $\exists z < S(y) \; (x \cdot z = y)$; $\exists y < S(x) \; (y \cdot y = x)$。最大公約数の場合: $z$ は $x$ と $y$ を除算し、$x$ と $y$ を除算する各 $w < S(x + y)$ は $z$ を除算します。ここで、「除算」が最初の式です。
3. 文は $\mathfrak{N}$ では有界であり、$y = 3$ では true です。 @prop:pa-delta-zero-absolute、$\mathsf{Q}$がそれを証明します。
:::

::: solution exr:pa-periodic
1. $0$ から周期 $3$ までの定期的。 $\exists y \, (x = y + y + y)$ で定義可能。
2. $0$ から周期 $10$ までの定期的。定義可能な。
3. @chk:pa-presburger への回答によれば、周期的ではありません。定義できません。
4. $10$ から周期 $1$ までの定期的。定義可能な。
5. 周期的ではありません: $2^k$ と $2^{k + 1}$ の間のギャップは拡大します。 @prop:dfn-presburger-periodic では定義できません。
:::

::: solution exr:pa-successor
1. $x = 0$、$S(0) \neq 0$の場合はQ1まで。 $S(S(x)) = S(x)$ の場合、Q2 までに $S(x) = x$ になります。したがって、ステップは成立し、帰納法によって主張が得られます。
2. $x + y = x$ と $y = S(z)$ の場合、$x + S(z) = x$、つまり @prop:pa-order のパート 1 に対して、Q8 による $x < x$ になります。つまり、第 3 四半期までに $y = 0$ になります。 Q1 に対して、$x + y = 0$ と $y = S(z)$ の場合は、$S(x + z) = 0$ になります。つまり、$y = 0$、および$x = x + 0 = 0$です。
3. @prop:pa-q-not-commutative、$a + \bar{1} = a$、$\bar{1} \neq 0$のモデルでは。
:::

::: solution exr:pa-q-model
1. $x = a$、$y = 3$: $a \cdot 4 = a$、および $a \cdot 3 + a = a + a = a$ の場合。 $x = 2$、$y = b$の場合: $2 \cdot S(b) = 2 \cdot b = b$、および$2 \cdot b + 2 = b + 2 = b$。
2. $0 + a = a$ と $0 + b = b$ です、そうです。乗算は可換ではありません: $a \cdot b = a$ と $b \cdot a = b$。
3. $\varphi(x, y)$ が $y + x = x + y$ と等しいとします。 $y = a$ では、$a + 0 = a = 0 + a$ 以降、$0$ で保持されます。 $n \in \mathbb{N}$ に対して $a + n = n + a$ の場合、$n + 1$ でも両側が $a$ になります。新しい $x$ の場合、$S(x) = x$ 以降、このステップが保持されます。しかし、$x = b$で失敗します。したがって、$\mathrm{I}_\varphi$ は false です。
:::

::: solution exr:pa-sigma-one
1. 証人は$x = 4$: $16 = 8 + 8$です。式 $\bar{4} \cdot \bar{4} = \bar{2} \cdot \bar{4} + \bar{8}$ は有界かつ真であるため、$\mathsf{Q}$ はそれを証明し、したがって $\sigma$ を証明します。
2. @prop:pa-q-not-commutative、$S(a) = a$のモデルで。したがって、$\mathsf{Q}$ のモデルは文を満たしており、$\mathsf{Q}$ はその否定を証明しません。したがって、$\mathsf{Q}$ は $\Sigma_1$ の各文が真であることを証明しますが、誤った各文は反論しません。
3. はい、@exr:pa-successor によります。
:::

::: solution exr:pa-no-sup
1. それぞれの非標準 $c$ は標準部分 (@prop:pa-standard-initial) の上限であり、@chk:pa-nonstandard によって非標準となる $c - \bar{1}$ も同様です。したがって、最小値の上限はありません。標準要素は、その後継要素が標準であるため、上限がありません。
2. $c$ が最小の場合、$c - \bar{1}$ は小さくなり、標準外になります。
3. 最小数の原則は、式で定義されたセットにのみ適用されます。非標準要素のセットは定義できません (@prop:pa-standard-not-definable)。
:::

::: solution exr:pa-descending
1. $c_{k + 1}$ を、$c = c_k$ に対する @thm:pa-order-type の証明の $d$ とします: $c_k = d + d$ または $c_k = d + d + \bar{1}$。この証明は、$c_{k + 1}$ が非標準であり、下位ブロックにあることを示しています。
2. $c_0' = c$ から始まる $c_{k + 1}' = c_k' + c_k'$ とします。
3. $\mathbb{N}$ では、シーケンスの項のセットに最小要素があり、これがシーケンスを終了します。 $\mathfrak{M}$ では、セット $\{c_0, c_1, \dots\}$ は定義できないため、最小数の原則は適用されません。
:::

::: solution exr:pa-goodstein-hand
1. $35 = 2^{2^2 + 1} + 2 + 1$と$100 = 2^6 + 2^5 + 2^2 = 2^{2^2 + 2} + 2^{2^2 + 1} + 2^2$。
2. $5 = 2^2 + 1$ は $3^3 + 1 - 1 = 27$ を与えます。基本 $3$ では、$27 = 3^3$ は $4^4 - 1 = 255$ になります。ベース $4$ では、$255 = 3 \cdot 4^3 + 3 \cdot 4^2 + 3 \cdot 4 + 3$ は $3 \cdot 125 + 3 \cdot 25 + 3 \cdot 5 + 3 - 1 = 467$ になります。したがって、シーケンスは $5, 27, 255, 467$ から始まります。
3. $m \geq 4$ の場合、$m$ の先頭項は $2^e$ で $e \geq 2$ となり、$3^{\beta_2(e)} \geq 3^e \geq 2^e + 2$ になります。他の項は縮小しません。つまり、$\beta_2(m) \geq m + 2$と$g_1 \geq m + 1$です。
:::

::: solution exr:pa-compute
1. シーケンスは $1, 0$ です。 $2, 2, 1, 0$;そして$3, 3, 3, 2, 1, 0$。 $4$ からの最初の項は $4, 26, 41, 60, 83, 109, 139, 173, 211, 253, 299, 348, \dots$ です。たとえば、ベース $4$ の $41 = 2 \cdot 4^2 + 2 \cdot 4 + 1$。
2. $10^4$ より上の最初の項は $g_{88} = 10\,085$ で、基本 $90$ で記述されます。 $10^5$ より上の最初の項は、ベース $307$ の $g_{305} = 100\,465$ です。
3. リストは $0$、$1$、および $100$ より下の素数です。 $x = 0$の場合は$y < 0$はなく、$x = 1$の場合は$0 \cdot 0 = 0$のみとなります。したがって、式は両方に当てはまり、「素数」には追加の結合 $\bar{1} < x$ が必要です。
:::

::: solution exr:pa-arith-laws
1. $z$ の誘導: $z = 0$ の場合は Q4 を使用します。 $x + S(z) = y + S(z)$ の場合、Q5 で $S(x + z) = S(y + z)$、Q2 で $x + z = y + z$ になります。
2. まず分配法則 $x \cdot (y + z) = x \cdot y + x \cdot z$、$z$ の帰納法、Q6、Q7、および $+$ の結合性。次に、$x$ の帰納法による $0 \cdot x = 0$。次に、$y$ の帰納法による $S(x) \cdot y = x \cdot y + y$: ステップは、$+$ の法則により、$S(x) \cdot S(y) = S(x) \cdot y + S(x) = x \cdot y + y + S(x) = x \cdot y + x + S(y) = x \cdot S(y) + S(y)$ です。可換性の後には、@prop:pa-add-commutative のように、これら 2 つから $y$ の帰納法が続きます。結合性は、分配法則による $z$ の帰納法によって続きます。
3. $x + S(u) = y$ の場合、$+$ の法則により $(x + z) + S(u) = y + z$ になります。製品の場合、$y \cdot z = (x + S(u)) \cdot z = x \cdot z + S(u) \cdot z$、$S(u) \cdot z = u \cdot z + z$ と $z = S(v)$、つまり $S(u) \cdot z = S(u \cdot z + v)$ と $x \cdot z < y \cdot z$。
:::

::: solution exr:pa-underspill
1. $\varphi$ が各境界を超えた標準要素で失敗した場合、$\chi(x)$ を $\exists y \, (x \leq y \wedge \neg \varphi(y, \bar{b}))$ とします。すると、各標準要素で $\chi$ が成り立ちます。オーバースピルにより、$\chi$ は非標準の $c$ に保持されるため、$\neg \varphi$ は非標準の $y \geq c$ に保持されます。これは仮定に矛盾します。
2. ヒントの式を$\chi(x)$とする。各規格 $\bar{n}$、規格 $y \geq \bar{n}$ で成立します。オーバースピルにより、それはある非標準の $c$ に保持され、次に $\varphi$ はある $y \geq c$ に保持されますが、これは非標準です。
:::

::: solution exr:pa-nonstandard-prime
1. 各 $n$ については、$\mathbb{N}$ に素数 $q > n$ が存在するため、$\Sigma_1$ 文は、有界行列を使用して $\mathfrak{N}$ で true になります。 @prop:pa-delta-zero-absolute により、$\mathfrak{M}$ が成立します。
2. $\varphi(x)$ を $\exists p \, (x < p \wedge \pi(p))$ とします。パート 1 では、各標準要素で成立します。オーバースピルにより、非標準 $c$ で成立し、$\mathfrak{M}$ の素数 $p > c$ が得られ、$p$ は非標準となります。
3. $d$ が $p$ を $d \neq \bar{1}, p$ で除算すると、$p = d \cdot w$ と $d, w < p$ が除算され、$\pi(p)$ は除かれます。 $n \geq 2$ を含む標準の $\bar{n}$ は、$p$ でも $\bar{1}$ でもありません。そのため、$p$ は分割されません。
:::

::: solution exr:pa-divisible-induction
1. $x = 0$ の場合は、$y = \bar{1}$ を入力します。 $y$ が $x$ に対して機能する場合、$y \cdot S(x)$ は $S(x)$ に対して機能します。各 $z \leq x$ は $y$ を除算し、$S(x)$ は $y \cdot S(x)$ を除算します。
2. $x$ 非標準と証人 $y$ を取り上げます。 $n \geq 1$ を備えた各標準 $\bar{n}$ は最大 $x$ であるため、$y$ を分割します。 @prop:pa-divisible-elementの証明と同様に、$y$は規格外です。
3. $\bar{n}$ と $n \geq 2$ が $k d + \bar{1}$ を除算すると、$k d$ が除算されるため、$\bar{1}$ が除算されます。
:::

::: solution exr:pa-order-only
1. @exr:dfn-ehrenfeucht、$\mathbb{N} + \mathbb{Z} \equiv (\mathbb{N}, <)$なので$\operatorname{Th}(\mathbb{N}, <)$のモデルになります。その非標準要素は、$\mathbb{Z}$ のコピーの要素であり、1 つのブロックを形成します。
2. 「最小ブロックなし」、「最大ブロックなし」、および「密度」のステップでは、$d$ と $c = d + d$ または $d + d + 1$、要素 $c + c$、および $a + f$ を使用します。それらはすべて加算を使用します。 $\mathbb{N} + \mathbb{Z}$ では、1 つのブロックが最小と最大であるため、最初の 2 つは失敗します。
3. はい。 Duplicator は、$\mathbb{N}$ と $\mathbb{N} + \mathbb{Z}$ の戦略により、$\mathbb{N} + \mathbb{Z}$ と $\mathbb{N} + \mathbb{Z} + \mathbb{Z}$ の $n$ ラウンドのゲームに勝利します。異なるブロック内の 2 つの点は $2^n$ よりも大きな距離にあるため、1 つのブロック内の遠く離れた 2 点と同じように見えます。
:::

::: solution exr:pa-paris-harrington
$n$、$k$、および $m$ のそれぞれの $N$ に不適切なカラーリングがあると仮定します。 $\{1, \dots, N\}$ のサブセットのカラーリングは制限の下で有限分岐ツリーを形成し、ケーニッヒの補題は、各 $\{1, \dots, N\}$ に対する制限が不良である $\mathbb{N}$ の $n$ 要素サブセットのカラーリング $C$ を与えます。無限ラムジー定理により、$C$ は 1 色の無限集合 $H$ になります。 $H$ の最初の $\max(m, \min H)$ 要素と、最大の $N$ 要素を取得します。このセットは$C$から$\{1, \dots, N\}$という矛盾した制限に適しています。難しい部分は独立性であり、[@paris1977] は $\mathsf{PA}$ の非標準モデルで証明されています。
:::

::: solution exr:pa-kirby-paris
基底 $2$ の $4$ から、$4 = 2^2$ により順序数 $\omega^{\omega}$ が得られます。次に、$26 = 2 \cdot 3^2 + 2 \cdot 3 + 2$ は $\omega^2 \cdot 2 + \omega \cdot 2 + 2$ を与え、$41$ は $\omega^2 \cdot 2 + \omega \cdot 2 + 1$ を与え、$60 = 2 \cdot 5^2 + 2 \cdot 5$ は $\omega^2 \cdot 2 + \omega \cdot 2$ を与え、$83 = 2 \cdot 6^2 + 6 + 5$ は $\omega^2 \cdot 2 + \omega + 5$ を与えます。順序数が減少します。 [@kirby1982]は、$\mathsf{PA}$の非標準モデルとの独立性を証明します。その背後にある理由の 1 つは、$m$ からステップ数に $m$ を送信する関数が、$\mathsf{PA}$ が合計することが証明される各関数よりも速く成長することです。
:::

::: solution exr:pa-tennenbaum
$p_n$ を $n$ 番目の素数とします。各 $N$ について、一部の $c$ には $n \in A$、$n < N$、$p_n \nmid c$ には $n \in B$、$n < N$ があるという文は、$\mathfrak{N}$ および $\Sigma_1$ に当てはまります。 $A$ と $B$ を限界までリストする式で書かれ、オーバースピルすると、すべての標準 $n$ で機能する 1 つの $c$ が得られます。 $C$を$n$と$p_n \mid c$のセットとします。次に$A \subseteq C$と$C \cap B = \emptyset$。 $+^{\mathfrak{M}}$ が計算可能であれば、$q$ と $r$ を検索し、$q$ の $p_n$ コピーの合計として $q \cdot p_n$ を計算することで、$r < p_n$ を含む $c = q \cdot p_n + r$ を見つけることができます。したがって、$A$ と $B$ の選択に対して、$C$ が決定可能になります。 [@kaye1991] は、$A$ と $B$ をリストする式を含む詳細を示します。
:::
