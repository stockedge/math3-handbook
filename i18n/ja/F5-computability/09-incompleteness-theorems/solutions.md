---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:ginc-sigma-one
1. いいえ、境界のある $\forall$ から始まります。ただし、$y \leq 5$ 以降は、有界式 $\forall x < \bar{5} \, \exists y < \bar{6} \, (x + y = \bar{5})$ と同等です。
2. はい。証人$\bar{2}$がいる真の$\Sigma_1$判決であり、$S(\bar{2})$は数字の$\bar{3}$です。
3. いいえ、$\mathfrak{N}$ および $\mathfrak{N} \models \mathsf{Q}$ では false です。 Q1でもそれは否定されています。
:::

::: answer chk:ginc-definable
1. $5$: ラベル $\ell(0)$ に 1 つ、各 $4$ レジスタに 1 つ。
2. 停止には次の構成はありません。これを論理和すると、停止した実行がどのような構成でも続行され、$\mathrm{Fin}$ が間違った出力を読み取る可能性があります。
3. いいえ。$\Sigma_1$ セットは c.e.です。 @thm:ginc-ce-sigma-one によるものであり、$\overline{K}$ は c.e ではありません。 (@prop:cenum-k-ce)。
:::

::: answer chk:ginc-representability
1. Q5 までに 2 回、Q4: $a + S(S(0)) = S(a + S(0)) = S(S(a + 0)) = S(S(a))$。 $\bar{2} + a$ の場合、Q5 の再帰は $a$ で実行する必要があり、これには帰納法が必要です。
2. これにより、$\theta(\bar{n}, u, \bar{j})$ は $u$ を $\bar{0}, \dots, \bar{j}$ のいずれかに強制法します。次に、$\mathsf{Q}$ は、非標準の $u$ に直面するのではなく、有限多くのケースをチェックします。
3. パート 2 の $n = 3$ は、$x \preceq \bar{3}$ または $\bar{3} \preceq x$ になります。最初のケースでは、$x$ はパート 1 による $\bar{0}, \dots, \bar{3}$ の 1 つです。$x = \bar{3}$、$\bar{0} + x = \bar{3}$ の場合。 $x = \bar{k}$ と $k \leq 2$、$\overline{2 - k} + \bar{k} = \bar{2}$ と @prop:pa-numerals 用。
:::

::: answer chk:ginc-halting
1. $\omega$ の一貫性。@thm:inc-first のパート 2 で $T \vdash \neg G_T$ を除外する必要があります。また、C.E.も許可されます。決定可能な公理の代わりに。
2. $T$ が一貫している場合はそうではありません。同点のルールでは、$T$ ごとにアルゴリズムが定義されるだけです。
3. はい。プログラム $P_{22}$ は停止しないため、$22 \notin K$ になります。
:::

::: answer chk:ginc-undecidable
1. いいえ、@prop:ginc-q-essentially では決定できませんが、1 要素構造の理論など、決定可能な一貫した拡張機能があります。
2. 何もありません。$\mathsf{Q}$ は本質的に決定不可能です (@prop:ginc-q-essentially)。
3. $\mathbb{Z}$ 内の $\mathbb{N}$ を取り出す式は二乗を使用しており、$\mathfrak{N}$ の積は $\mathbb{Z}$ の定義可能な演算の制限でなければなりません。
:::

::: answer chk:ginc-second
1. 書かれているように、どちらでもない。それは $\neg \Box \bot$ であり、$\mathsf{PA}$ は $\Box \bot$ が $\Sigma_1$ 文 (@sec:ginc-second) と同等であることを証明します。したがって、$\mathrm{Con}_T$ は、$\mathsf{PA}$ の $\Pi_1$ 文と同等です。
2. はい。 $T \vdash \Box H \to H$、つまり $T \vdash H$ by @thm:ginc-lob。
3. D1 と D2、それぞれ 2 回。 D3は1回使用です。
:::

::: answer chk:ginc-tennenbaum
1. すべての $n, w \in \mathbb{N}$ に対して $\bar{n} < N$ および $\bar{w} < N$ を設定し、すべての標準証人が $N$ 未満にカウントされるようにします。
2. $\bar{0}^{\mathfrak{M}}$ と $\bar{1}^{\mathfrak{M}}$ は固定番号で、$\overline{n + 1}^{\mathfrak{M}} = \bar{n}^{\mathfrak{M}} +^{\mathfrak{M}} \bar{1}^{\mathfrak{M}}$ は Q4 と Q5 によって決まります。
3. はい: $S^{\mathfrak{M}}(x) = x +^{\mathfrak{M}} \bar{1}^{\mathfrak{M}}$。
:::

## 演習

::: solution exr:ginc-is-sigma-one
1. $\Sigma_1$。
2. 制限された $\forall$ が最初に来るため、$\Sigma_1$ ではありません。これは、有界 $\forall z < y \, \exists u < S(y) \, (u + z = y)$、つまり $\Sigma_1$ 式と同等です。
3. $\Sigma_1$ ではありません。これは、$\Pi_1$ 式 $\forall u \, \neg (u \cdot u = x)$ と同等です。 $u \geq 1$ の $u \leq u \cdot u$ なので、有界の $\forall u < S(x) \, \neg (u \cdot u = x)$ とも同等です。
4. これは、$\mathfrak{N}$ のすべての $x$ に当てはまります。したがって、書かれたとおり $\Sigma_1$ ではありませんが、$x = x$ と同等になります。
:::

::: solution exr:ginc-composite
$\gamma(x)$ を $\exists y < x \, \exists z < x \, (\bar{1} < y \wedge \bar{1} < z \wedge x = y \cdot z)$ とします。 $x = yz$ と $y, z > 1$ の因数分解は $y, z < x$ になります。有界なので$\Sigma_1$。両方の文は制限されており、@prop:pa-delta-zero-absolute によって決定されます。$91 = 7 \cdot 13$ がある場合、$\gamma(\overline{91})$ は true であり、$13$ が素数であるため、$\gamma(\overline{13})$ は false です。
:::

::: solution exr:ginc-two-plus-two
Q5 までに $\bar{2} + \bar{2} = \bar{2} + S(\bar{1}) = S(\bar{2} + \bar{1})$、Q5 までに $= S(S(\bar{2} + 0))$、Q4 までに $= S(S(\bar{2}))$。最後の項は数字 $\bar{4}$ です。
:::

::: solution exr:ginc-search
$\pi(x, y) = T(x + y) + y$ であるため、コード $0$ から $5$ は $x + y \leq 2$ とのペアとなり、$6$ は $(3, 0)$ となり、製品 $0$ となります。コード $7$ は $(2, 1)$ であり、機能します。したがって、`Search` は、テスト `TestSearch` がチェックするように、$z = 7$ で $(2, 1)$ を見つけます。もう 1 つのソリューション $(1, 2)$ にはコード $8$ があります。
:::

::: solution exr:ginc-factorial
$\mathrm{Fact}(x, y)$ とする
$$ \exists c \, \exists d \, \bigl( B(c, d, 0, \bar{1}) \wedge \forall i < x \, \exists u < S(c) \, \exists v < S(c) \, (B(c, d, i, u) \wedge B(c, d, S(i), v) \wedge v = u \cdot S(i)) \wedge B(c, d, x, y) \bigr) . $$
$c$ と $d$ は、$1$ で始まり、各ステップで $i + 1$ を乗算し、$x$ の場所で $y$ で終わるシーケンスをコーディングすると言っています。このようなシーケンスは $0!, 1!, \dots, x!$ です。 @thm:inc-beta により、シーケンスにはコードが含まれます。 $\beta(c, d, i) \leq c$ であるため、境界 $S(c)$ は正しいです。
:::

::: solution exr:ginc-q-theorems-ce
$\mathsf{Q}$ には 8 つの公理があるため、その定理は次のようになります。 by @thm:cenum-theories。 $\mathfrak{N} \models \mathsf{Q}$ 以降、@thm:ginc-undecidable のパート 1 では決定できません。反駁された文は、$\sigma \mapsto \neg \sigma$ に基づく定理のプリイメージを形成するため、それらは c.e. です。 $\mathsf{Q}$ が $\neg \sigma$ に反論したとき、まさに $\mathsf{Q} \vdash \sigma$ となるため、それらは決定可能ではありません。
:::

::: solution exr:ginc-pi-one
$S(a) = a$ と $S(b) = b$ とします。 $y \in \mathbb{N}$ の場合は $a + y = a$ と $b + y = b$ にし、すべての $x$ の場合は $x + a = b$ と $x + b = a$ にします。 $y \neq 0$、$0 \cdot a = 0 \cdot b = 0$を$x \cdot 0 = 0$、$a \cdot y = b$、$b \cdot y = a$とし、$n \geq 1$を$n \cdot a = a$、$n \cdot b = b$とします。 Q8で$<$を定義します。 $\mathbb{N}$ では通常の操作となります。

$a$、$b$は$S$で固定されるため、Q1～Q3が成立します。 $y = a$ を含む Q5 の場合、$S(b) = b$ 以降、両側は $b$ になります。 $y = b$ は両方とも $a$ です。 $y = a$ の Q7 の場合: $x = n \geq 1$ の場合は $n \cdot a + n = a + n = a$。 $x = a$の場合は$a \cdot a + a = b + a = b = a \cdot a$。 $x = b$の場合は$b \cdot a + b = a + b = a = b \cdot a$。 $y = b$と$y \in \mathbb{N}$のケースは似ています。つまり、これは$\mathsf{Q}$のモデルであり、その中には$\bar{0} + a = b \neq a$があります。
:::

::: solution exr:ginc-presburger-fails
@prop:ginc-graph で失敗します。乗算がなければ、$\beta$ 関数は存在しないため、加算の公式は実行全体を表しません。その場合、@thm:ginc-ce-sigma-one と @prop:ginc-rosser には何も開始する必要がありません。実際、$(\mathbb{N}, +)$ で定義可能なすべてのセットは、最終的には周期的になります (@prop:dfn-presburger-periodic)。したがって、$K$、セット $A$ および $B$、および正方形はそこでは定義できません。
:::

::: solution exr:ginc-self-inconsistent
$T$ が矛盾している場合は、$\mathfrak{N} \models \mathsf{PA}$ 以降、@thm:inc-second に対して $\mathsf{PA} \vdash \mathrm{Con}_{\mathsf{PA}}$ になります。 $\mathsf{PA}$ からの各派生は $T$ からの派生であり、$\mathsf{PA}$ はコードに関してこれを証明するため、$\mathsf{PA} \vdash \neg \mathrm{Con}_{\mathsf{PA}} \to \neg \mathrm{Con}_T$ になります。したがって、$T \vdash \neg \mathrm{Con}_T$。最後に、$\mathrm{Con}_{\mathsf{PA}}$ は true なので、$\mathfrak{N} \not\models T$ になります。
:::

::: solution exr:ginc-lob-cases
$\bar{0} = \bar{0}$ については、$T$ が証明しているので、そうです。 $\bot$ の場合、$\Box \bot \to \bot$ は $\mathrm{Con}_T$ で、@thm:ginc-lob は $T \vdash \bot$ になります。 $\mathrm{Con}_T$ の場合、定理により @thm:inc-second に対して $T \vdash \mathrm{Con}_T$ が得られます。だから最初だけ。
:::

::: solution exr:ginc-graph-sigma-one
$f$ が $P$ によって計算される場合、$\mathrm{Graph}_P$ はそのグラフ (@prop:ginc-graph) を定義します。逆に、$\Sigma_1$ グラフは c.e. です。 by @thm:ginc-ce-sigma-one。次に、$f$ が計算可能になります。$x$ で、グラフをリストし、$(x, y)$ がリストされた最初の $y$ を出力します。計算可能な合計 $f$ の場合、グラフは決定可能です。$f(x)$ を計算し、それを $y$ と比較します。決定可能なグラフは c.e. なので、$f$ は計算可能です。
:::

::: solution exr:ginc-represented-computable
$\psi$ は $f$ を表します。入力 $n$ に対して、$\psi(\bar{n}, \bar{m})$ という文が現れるまで $\mathsf{Q}$ (@thm:cenum-theories) の定理を列挙し、$m$ を出力します。 $m = f(n)$に登場します。一部の $m \neq f(n)$ に表示された場合は $\mathsf{Q} \vdash \bar{m} = \overline{f(n)}$、$\mathsf{Q} \vdash \bar{m} \neq \overline{f(n)}$ には @prop:pa-numerals が表示されます。 $\mathfrak{N} \models \mathsf{Q}$以降、これは不可能です。
:::

::: solution exr:ginc-productive
セットはC.E. @thm:cenum-theories によるものなので、インデックス $i$ があります。 $T$ は、$e \in K$ ごとに $\kappa(\bar{e})$ を証明し、真の文のみを証明するため、$W_i \subseteq \overline{K}$ になります。 $i \in W_i$ の場合、$\varphi_i(i)$ が定義されるため、$i \in K$ となり、矛盾します。したがって、$i \notin W_i$、つまり $i \notin K$ になります。したがって、$\neg \kappa(\bar{i})$ は真ですが、$T$ はそれを証明しません。
:::

::: solution exr:ginc-lob-from-second
$T' = T + \neg \varphi$ にしましょう。 $T \nvdash \varphi$ 以来一貫性があり、決定可能な公理があります。仮説 $T' \vdash \neg \Box \varphi$ から、$T' \vdash \neg \varphi$ 以降。演繹定理を形式化すると、$T' \vdash \mathrm{Con}_{T'}$。これは、@thm:inc-second の $T'$ と矛盾します。
:::

::: solution exr:ginc-godel1931
$\mathrm{Prf}_T$ を @prop:ginc-derivability と同様に取り、$\theta(x, y, w)$ を、出力 $\bar{1}$ を使用して、@thm:ginc-representability の証明で構築される有界式とします。次に、$\Box G$ は、$\psi$ の最初の結合である $\Sigma_1$ 文 $\sigma = \exists x \, \exists w \, \theta(x, \overline{\ulcorner G \urcorner}, w)$ を意味します。 $\sigma$ が true の場合、一部の $x$ は $G$ の派生をコード化します。では、$T \vdash \neg G$ にしましょう。そうすると、$T \vdash \Box G$ となるので、$T \vdash \sigma$、そして $\sigma$ が仮説により真となります。したがって、$T \vdash G$、および$T$は矛盾しているため、$\Sigma_1$の誤った文$\bar{0} = \bar{1}$が証明されます。

この証明で使用される文では、仮説はより弱いです。 $T$ が $\omega$ 矛盾しないものとし、$T$ が $\theta$ 有界の偽文 $\exists x \, \exists w \, \theta(x, w)$ を証明するとします。 $\exists u \, (x + u = v)$の場合は$x \sqsubseteq v$と書き、$\varphi(v) = \exists x \, \exists w \, (x \sqsubseteq v \wedge w \preceq v \wedge \theta(x, w))$とします。次に、$T \vdash \exists v \, \varphi(v)$、$v = x + w$。 @lem:ginc-order と同様に、$\mathsf{Q}$ は、$x \sqsubseteq \bar{n}$ と $w \preceq \bar{n}$ が、$j, k \leq n$ で $x$ と $w$ の数字 $\bar{j}, \bar{k}$ を作ることを証明します。各 $\theta(\bar{j}, \bar{k})$ は false であり、制限されているため、すべての $n$ の $\mathsf{Q} \vdash \neg \varphi(\bar{n})$、および $T$ は $\omega$ の一貫性がありません。

$T = \mathsf{PA} + \neg \mathrm{Con}_{\mathsf{PA}}$ の場合、@exr:ginc-self-inconsistent と一致し、$\theta(w)$ は、$w$ が $\mathsf{PA}$ からの $\bot$ の派生をコード化するとします。続いて$T \vdash \exists w \, \theta(w)$。 $\mathsf{PA}$ は一貫しているため、各 $\theta(\bar{n})$ は false、$T \vdash \neg \theta(\bar{n})$ になります。
:::

::: solution exr:ginc-tennenbaum1959
計算上、$q_0, q_1, \dots$ が $\mathbb{Q}$ を繰り返しなしでリストし、$\zeta(z)$ を $z \geq 0$ の場合は $2z$、$z < 0$ の場合は $-2z - 1$ とします。番号 $2n$ は標準の $n$ を表し、$2 \pi(i, \zeta(z)) + 1$ は $q_i$ にある $\mathbb{Z}$ のコピーの要素 $z$ を表します。偶数を$n$で注文し、奇数の下に置きます。 $q_i < q_{i'}$、または $i = i'$ と $z < z'$ の場合は、$(i, z)$ を $(i', z')$ の下に置きます。各比較では 2 つの数値をデコードし、有理数を比較するため、順序は計算可能です。そのタイプは $\mathbb{N}$ で、その後に $\mathbb{Z}$ の $\mathbb{Q}$ コピーが続きます。
:::

::: solution exr:ginc-compute
1. 式には $76$、$115$、$78$ 原子 $B$ があり、3 つすべて $\Sigma_1$ です。
2. $(2, 1)$ では、実行は $t = 11$、$21$、および $8$ ステップを実行します。数字 $d$ には $81$、$222$、$55$ の数字があり、数字 $c$ には $4891$、$29518$、$2505$ の数字があります。
3. `TestFormula` が確認したように、すべてのチェックに合格します。
:::

::: solution exr:ginc-lean-beta
```lean
example : Nat.beta (Nat.unbeta [2, 7, 1]) 1 = 7 := by
  have := Nat.beta_unbeta_coe [2, 7, 1] ⟨1, by decide⟩
  simpa using this
```

`Nat.unbeta` は、@alg:ginc-witness のステップ 2 を実行します。リストのコードを見つけます。 Mathlib は、$(c, d)$ のペアを 1 つの数値にパックします。
:::
