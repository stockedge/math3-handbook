---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:inc-numbering
1. 文字列 $\neg \neg \bot$ は $\langle 2, 2, 1 \rangle = 2^3 \cdot 3^3 \cdot 5^2$ になります。文字列 $< 0 \, 0$ は $\langle 16, 12, 12 \rangle = 2^{17} \cdot 3^{13} \cdot 5^{13}$ になります。
2. いいえ: $7$ は分割しますが、$5$ は分割しません。はい: $2 \cdot 3 \cdot 5 = \langle 0, 0, 0 \rangle$。
3. オープン仮定が $T$ にない場合にも、チェッカーは「いいえ」と答える必要があります。 $T$ をリストするプログラムは、有限時間後に各公理を出力しますが、文が公理ではないとは決して言わないため、チェッカーは永遠に待つ可能性があります。
:::

::: answer chk:inc-beta
1. 係数は $3, 5, 7, 9$ で、$100$ の余りは $1, 0, 2, 1$ です。
2. 証明は、$m_i$ と $m_j$ の共通素数 $p$ が $j - i$ を除算するため、$p \leq k$ となり、$d = s!$ を除算するには $p$ が必要であることを示しています。 $k \leq s$の場合も同様です。 $s < k$ を使用すると、$s$ と $k$ の間の素数で 2 つの係数を割り算できます。
3. 式は$\exists c \, \exists d \; \bigl( B(c, d, 0, \bar{1}) \wedge \forall i < x \; \exists w < S(c) \; ( B(c, d, i, w) \wedge B(c, d, S(i), w \cdot S(i)) ) \wedge B(c, d, x, y) \bigr)$です。
:::

::: answer chk:inc-representable
1. @prop:pa-numerals、$\mathsf{Q} \vdash \bar{n} \cdot \bar{n} = \overline{n^2}$ のパート 1 による。等価性のルールにより、$\mathsf{Q} \vdash \bar{n} \cdot \bar{n} = y \leftrightarrow y = \overline{n^2}$ および ${\forall}\mathrm{I}$ は $y$ の普遍閉包を与えます。
2. $\mathrm{num}(2) = \langle 13, 13, 12 \rangle = 2^{14} \cdot 3^{14} \cdot 5^{13}$。文字列 $\neg = v_0 \, 0$ は $m = \langle 2, 9, 17, 12 \rangle = 2^3 \cdot 3^{10} \cdot 5^{18} \cdot 7^{13}$ になります。数字 $\mathrm{diag}(m)$ は、この $m$ の数字を含む文 $\neg (\bar{m} = 0)$ に属します。
3. 一般的にはそうではありません。表現も$n \notin R$ごとに$\mathsf{Q} \vdash \neg \varphi(\bar{n})$を求めており、$\mathfrak{N}$における$\neg \varphi(\bar{n})$の真偽は$\mathsf{Q}$では証明されません。
:::

::: answer chk:inc-diagonal
1. 固定小数点 $\sigma$ には $\mathsf{Q} \vdash \sigma \leftrightarrow \overline{\ulcorner \sigma \urcorner} = \overline{\ulcorner \sigma \urcorner}$ があるため、その数はそれ自体に等しいと言えます。 $\mathsf{Q}$ がそれを証明しており、$\mathfrak{N}$ でも当てはまります。
2. 逆の方向では、$\mathrm{Diag}(\bar{m}, y) \wedge \psi(y)$ の $y$ の代わりに数字 $\overline{\ulcorner \sigma \urcorner}$ を置きます。
3. 「$\mathrm{Diag}(\bar{m}, y)$、つまり$y = \overline{\ulcorner \sigma \urcorner}$」というステップでは、$\mathsf{Q}$内にあるため、$\mathsf{Q}$の各モデルで保持する必要があります。 $\mathrm{Diag}$ が $\mathfrak{N}$ のグラフのみを定義した場合、引数は $\mathsf{Q}$ からの派生ではなく、$\mathfrak{N} \models \sigma \leftrightarrow \psi(\overline{\ulcorner \sigma \urcorner})$ を与えます。
:::

::: answer chk:inc-tarski
1. $\mathsf{Q} \vdash \lambda \leftrightarrow \neg \mathrm{True}(\overline{\ulcorner \lambda \urcorner})$ から $\mathfrak{N}$ でのこの二条件の真実へのステップで、健全性によって。
2. 真の有界文は、$\mathrm{Tr}$ の適切なサブセットを形成します。定理は、集合 $\mathrm{Tr}$ 全体は定義可能ではないが、その部分集合は定義可能であることを示しています。
3. いいえ。文のゲーデル数のセットは決定可能であるため、式 $\mathrm{Sent}(y)$ で定義されます。 $\theta(y)$ が $X$ を定義した場合、$\mathrm{Sent}(y) \wedge \neg \theta(y)$ は $\mathrm{Tr}$ を定義します。
:::

::: answer chk:inc-statements
1. $\mathsf{PA}$ の各公理は $\mathfrak{N}$ で真であるため、$\mathsf{PA}$ は $\omega$ に矛盾がなく、パート 2 が適用されます。
2. $\mathsf{Q}$ のパート 1 では $G_{\mathsf{Q}}$ が true であるため、$T$ は $\mathfrak{N}$ で true になります。したがって、$T$ は $\omega$ と整合性があり、$\mathrm{Prf}_T$ から構築され、$G_{\mathsf{Q}}$ とは異なる独自の文 $G_T$ を決定しません。
3. 矛盾した理論により $\bot$ が証明され、$\bot$ から各文の後に ${\bot}\mathrm{E}$ が続きます。 $T$ が矛盾しないという仮説では、両方の定理でこのケースが除外されます。
:::

::: answer chk:inc-road
1. この言語には乗算がないため、$\mathsf{Q}$ は含まれません。
2. $\mathfrak{M} \models \neg G_{\mathsf{PA}}$、つまり $\mathfrak{M} \models \mathrm{Prov}_{\mathsf{PA}}(\overline{\ulcorner G_{\mathsf{PA}} \urcorner})$、そしてそのような $c$ が存在します。 @thm:inc-first、$\mathsf{PA} \nvdash G_{\mathsf{PA}}$ のパート 1 により、つまり $n$ ごとに $\mathsf{Q} \vdash \neg \mathrm{Prf}_{\mathsf{PA}}(\bar{n}, \overline{\ulcorner G_{\mathsf{PA}} \urcorner})$ になります。これらの文は $\mathfrak{M}$ で成立するため、各 $n$ については $c \neq \bar{n}^{\mathfrak{M}}$ になります。
3. @cor:inc-church の証明は、$T \vdash \sigma$ を決定するプログラムから始まり、定理の集合を直接表現します。 @thm:inc-first の証明には、$T$ からの導出を表す式 $\mathrm{Prf}_T$ が必要で、導出のチェッカーには決定可能な一連の公理が必要です。
:::

## 演習

::: solution exr:inc-code
1. $\forall v_0 = v_0 \, v_0$ は $\langle 7, 17, 9, 17, 17 \rangle = 2^8 \cdot 3^{18} \cdot 5^{10} \cdot 7^{18} \cdot 11^{18}$ を与えます。 $< 0 \, S \, 0$ は $\langle 16, 12, 13, 12 \rangle = 2^{17} \cdot 3^{13} \cdot 5^{14} \cdot 7^{13}$ を与えます。 $(\bot \to \bot)$ は $\langle 10, 1, 5, 1, 11 \rangle = 2^{11} \cdot 3^2 \cdot 5^6 \cdot 7^2 \cdot 11^{12}$ を与えます。
2. 指数は $\langle 2, 9, 12, 12 \rangle$、文字列 $\neg = 0 \, 0$、つまり $\neg (0 = 0)$ を与えます。
:::

::: solution exr:inc-decode
1. $72 = \langle 2, 1 \rangle$、式 $\neg \bot$。
2. $100$ はコードではありません。$5$ はそれを分割しますが、$3$ は分割しません。
3. $108 = \langle 1, 2 \rangle$ は文字列 $\bot \neg$ であり、数式ではありません。
4. $6 = \langle 0, 0 \rangle$ はコードですが、$0$ という番号を持つシンボルはないため、文字列の番号ではありません。
5. 番号は $\langle 9, 17, 12 \rangle$、文字列 $= v_0 \, 0$、式 $x = 0$ です。
:::

::: solution exr:inc-beta-values
1. 係数は $4, 7, 10, 13$ で、$1000$ の余りは $0, 6, 0, 12$ です。
2. $763\,101 = 7 \cdot 109\,014 + 3 = 13 \cdot 58\,700 + 1 = 19 \cdot 40\,163 + 4 = 25 \cdot 30\,524 + 1 = 31 \cdot 24\,616 + 5$。
3. $d = 0$ の場合、各モジュロは $1$ で、$1$ の各剰余は $0$ です。
:::

::: solution exr:inc-injective
1. どちらのコードも $2^1 = 2^1 \cdot 3^0$ です。
2. 各エントリが少なくとも $1$ である場合、$p_1, \dots, p_k$ のそれぞれがコードを分割するため、$k$ はコードを分割する最大の素数のインデックスとなり、エントリは指数になります。各シンボル番号は少なくとも $1$ です。
3. 最後のエントリが $0$ でない場合、$p_k$ はコードを分割し、コードを分割する最大の素数になります。したがって、$k$ が決定され、エントリが指数になります。導出コードの最後のエントリは式または前提の番号であるため、少なくとも $2$ になります。ツリー上の帰納法によって、コードは依然として導出を決定します。
:::

::: solution exr:inc-find-beta
1. $s = 2$、$d = 2! = 2$、係数は $3, 5, 7$ です。ステップ $i = 0$: $t = 2$、つまり $c = 2$ と $M = 3$。ステップ $i = 1$: $2 + 3t \equiv 0 \pmod 5$ は $t = 1$ を与えるので、$c = 5$ と $M = 15$ になります。ステップ $i = 2$: $5 + 15 t \equiv 1 \pmod 7$、および $15 \equiv 1$、つまり $t = 3$、$c = 50$、および $M = 105$。
2. はい。中国の剰余定理により、これら 3 つの剰余を持つ数値は 1 クラス モジュロ $105$ を形成し、$50$ はその最小値になります。
:::

::: solution exr:inc-double
1. @prop:pa-numerals、$\mathsf{Q} \vdash \bar{n} + \bar{n} = \overline{2n}$ のパート 1 による。等価性のルールでは、変数 $y$ に対する $\mathsf{Q} \vdash y = \bar{n} + \bar{n} \leftrightarrow y = \overline{2n}$、および ${\forall}\mathrm{I}$ が要求を与えます。
2. @prop:pa-numeralsのパート4です。
3. $a_0, \dots, a_{x + 1}$ と $a_i = F_i$ のシーケンスを使用します。
$$ \begin{aligned} \exists c \, \exists d \; \Bigl( &B(c, d, 0, 0) \wedge B(c, d, \bar{1}, \bar{1}) \\ &\wedge \forall i < x \; \exists u < S(c) \; \exists w < S(c) \; \bigl( B(c, d, i, u) \wedge B(c, d, S(i), w) \wedge B(c, d, S(S(i)), u + w) \bigr) \\ &\wedge B(c, d, x, y) \Bigr) . \end{aligned} $$
:::

::: solution exr:inc-formula-codes
1. @alg:inc-decode を実行します。ステップ 1 では、@prop:inc-coding-injective のパート 2 を使用して、番号がコードであるかどうかをテストします。各ステップが停止するため、アルゴリズムが決定します。
2. 数値をデコードし、ビルド時の再帰によって数式の自由変数を計算し、何もない場合は「はい」と答えます。
3. 公理の 8 つのゲーデル数を 1 回計算し、比較します。 @prop:inc-coding-injective のパート 3 により、数値は 8 つの数値の 1 つである場合にのみ公理に属します。
:::

::: solution exr:inc-con-pa
1. $T \vdash \bot$ の場合、$\mathsf{PA} \vdash \neg \neg \mathrm{Con}_{\mathsf{PA}}$ × ${\neg}\mathrm{I}$、つまり $\mathsf{PA} \vdash \mathrm{Con}_{\mathsf{PA}}$ になります。 $\mathsf{PA}$ は一貫しているため、これは @thm:inc-second と矛盾します。
2. $\varphi(x) = \mathrm{Prf}_{\mathsf{PA}}(x, \bar{4})$ にしましょう。 $\neg \mathrm{Con}_{\mathsf{PA}}$は$\neg \neg \exists x \, \varphi(x)$なので、$T \vdash \exists x \, \varphi(x)$。 $n$ は $\mathsf{PA}$ からの $\bot$ の派生をコーディングしないため、各 $n$ に対して $\mathsf{Q} \vdash \neg \varphi(\bar{n})$ がコード化されます。
3. いいえ: $\mathsf{PA}$ は一貫しているため、$\mathfrak{N}$ の $\neg \mathrm{Con}_{\mathsf{PA}}$ は false になります。したがって、$T$ は一貫性があり、$\mathsf{Q}$ を含み、決定可能な一連の公理を持ち、$\omega$ と一貫性がありません。一貫性は $\omega$ に一貫性を与えず、@thm:inc-first のパート 2 は $T$ には適用されません。
:::

::: solution exr:inc-compute
1. 公式の文字列は $\forall v_0 \, \neg = S v_0 \, 0$ で、番号は $\langle 7, 17, 2, 9, 13, 17, 12 \rangle = 2^8 \cdot 3^{18} \cdot 5^3 \cdot 7^{10} \cdot 11^{14} \cdot 13^{18} \cdot 17^{13}$ です。 $73$ の数字があり、$148\,124\,492\,391$ で始まります。デコードは公理を返します。
2. $\mathrm{num}(0) = 2^{13} = 8192$と$\mathrm{num}(1) = 2^{14} \cdot 3^{13}$。 $n = 0, \dots, 5$の桁数は$4, 11, 20, 32, 47, 62$です。
3. アルゴリズムは $d = 120$ および $c = 1\,041\,664\,367\,186$ を返します。両方のペアがシーケンスをコード化します。証明には $d = s!$ が必要ですが、これはここで必要な値よりもはるかに大きくなります。
:::

::: solution exr:inc-beta-lcm
1. $d$ を $1, \dots, s$ の最小公倍数とします。素数 $p$ が $m_i$ と $m_j$ を $i < j$ で除算する場合、前と同様に $p$ が $j - i$ を除算するため、$p \leq s$ と $p$ は $d$ を除算します。次に、$p$ は $m_i - (i + 1) d = 1$ を除算しますが、これは false です。 $a_i \leq s \leq d < m_i$も。証明の残りの部分は変更されていません。
2. 係数は $4, 7, 10, 13$ です。エントリ $\beta(c, 3, 0) = 1$ には $c$ 奇数が必要で、$\beta(c, 3, 2) = 0$ には $c$ を除算するための $10$ が必要です。いいえ、$c$ には両方の特性があります。
:::

::: solution exr:inc-diagonal-parameters
$x$ および $y$ が $z_1, \dots, z_j$ と異なるように、また $\psi$ で $x$ が発生しないように、変数の名前を変更します。自由変数が $x, z_1, \dots, z_j$ の範囲内にある式の数 $m$ について、$x$ の自由出現の代わりに $\bar{m}$ を含む式の数を $\mathrm{diag}(m)$ とし、それ以外の場合は $\mathrm{diag}(m) = 0$ とします。プログラムが計算するため、式 $\mathrm{Diag}$ で表されます。 $\chi_0(x, z_1, \dots, z_j) = \exists y \, (\mathrm{Diag}(x, y) \wedge \psi(y, z_1, \dots, z_j))$、$m = \ulcorner \chi_0 \urcorner$、$\chi = \chi_0(\bar{m}, z_1, \dots, z_j)$とします。次に$\mathrm{diag}(m) = \ulcorner \chi \urcorner$と$\mathsf{Q} \vdash \forall y \, (\mathrm{Diag}(\bar{m}, y) \leftrightarrow y = \overline{\ulcorner \chi \urcorner})$。 @thm:inc-diagonal の証明の 2 つの導出は、自由変数として $z_1, \dots, z_j$ を使用して実行されます。これは、それらの中にこれらの変数をバインドするルールがないためです。
:::

::: solution exr:inc-tarski-models
1. $\lambda$ を $\neg \mathrm{True}(y)$ の固定点とする。 $\mathfrak{M} \models \mathsf{Q}$なので健全性は$\mathfrak{M} \models \lambda \leftrightarrow \neg \mathrm{True}(\overline{\ulcorner \lambda \urcorner})$になります。 $\mathfrak{M} \not\models \lambda$ の場合に限り、$\mathrm{True}$、$\mathfrak{M} \models \lambda$ のプロパティを使用します。
2. このような式は、$\mathsf{Q}$ のモデルである $\mathfrak{N}$ のパート 1 のプロパティを持ちます。
:::

::: solution exr:inc-th-not-listable
1. プログラムに $\operatorname{Th}(\mathfrak{N})$ がリストされているとします。数値 $n$ については、それをデコードします。文ではない場合は、「いいえ」と答えてください。文 $\sigma$ の場合、$\sigma$ または $\neg \sigma$ が表示されるまでリストを実行します。これは、そのうちの 1 つが true であるため発生します。$\sigma$ が表示されたら、「はい」と答えます。これで$\mathrm{Tr}$が決まります。 @prop:inc-representability のパート 2 により、式 $\theta$ は $\mathsf{Q}$ の $\mathrm{Tr}$ を表し、$\mathfrak{N} \models \mathsf{Q}$ 以降、$\theta$ は $\mathfrak{N}$ の $\mathrm{Tr}$ を定義します。これは @thm:inc-tarski と矛盾します。
2. すべてのペア $(n, k)$ を一定の順序で実行します。各ペアについて、$n$ をデコードし、それが $\varphi$ で区切られた文 $\exists x \, \varphi(x)$ であるかどうかをテストします。その場合は、@alg:pa-delta-zero で $\mathfrak{N} \models \varphi(\bar{k})$ を決定し、答えが「はい」の場合は $n$ を出力します。真の $\Sigma_1$ 文には証人 $k$ がいるため、その番号が出力され、他の番号は出力されません。
:::

::: solution exr:inc-rosser
1. 最初のクレーム、$n$ の誘導。 $v + z = 0$にしましょう。 $z \neq 0$ の場合、Q3 で $z = S(w)$、Q5 と Q1 で $v + S(w) = S(v + w) \neq 0$ となり、矛盾します。 $n + 1$ の場合は、$v + z = S(\bar{n})$ とします。 $z \neq 0$の場合、Q2までに$z = S(w)$、$S(v + w) = S(\bar{n})$、$v + w = \bar{n}$となります。 $n$ のクレームにより、$w$ は $\bar{0}, \dots, \bar{n}$ の 1 つであるため、$z$ は $\bar{1}, \dots, \overline{n + 1}$ の 1 つになります。 2 番目のクレーム: Q4 までの $n = 0$、$x + 0 = x$、つまり $\bar{0} \leq x$。 $n + 1$の場合、$x \neq 0$の場合、$x = S(y)$。 $n$ の主張により、$y$ は $\bar{0}, \dots, \bar{n}$、または $v$ の一部の $v + \bar{n} = y$ のいずれかであり、Q5 では $x = S(v + \bar{n}) = v + S(\bar{n})$ となります。
2. $\mathrm{Neg}$は否定を表すので$\mathsf{Q} \vdash R_T \leftrightarrow \forall x \, (\mathrm{Prf}_T(x, \overline{\ulcorner R_T \urcorner}) \to \exists z \, (z \leq x \wedge \mathrm{Prf}_T(z, \overline{\ulcorner \neg R_T \urcorner})))$となります。コード $n$ の派生を持つ $T \vdash R_T$ を想定します。 $T$ は一貫しているため、$T \nvdash \neg R_T$ であるため、各 $k$ については $\mathsf{Q} \vdash \neg \mathrm{Prf}_T(\bar{k}, \overline{\ulcorner \neg R_T \urcorner})$ になります。 $x = \bar{n}$：証人を置く $z \leq \bar{n}$ はパート 1 で $\bar{0}, \dots, \bar{n}$ の 1 つであり、それぞれが反論されます。したがって、$T \vdash \neg R_T$ と $T$ は矛盾します。コード $n$ の派生を持つ $T \vdash \neg R_T$ を想定します。次に、$T \nvdash R_T$、したがって、$\mathsf{Q}$ は、$k$ および $\mathsf{Q} \vdash \mathrm{Prf}_T(\bar{n}, \overline{\ulcorner \neg R_T \urcorner})$ ごとに $\mathrm{Prf}_T(\bar{k}, \overline{\ulcorner R_T \urcorner})$ を反論します。 $x$ と $\mathrm{Prf}_T(x, \overline{\ulcorner R_T \urcorner})$ を組み合わせてください。パート 1 では、$x$ は反駁された $\bar{0}, \dots, \bar{n}$、または $\bar{n} \leq x$ のいずれかであり、その後 $z = \bar{n}$ が証人になります。したがって、$\mathsf{Q} \vdash R_T$ と $T$ は矛盾します。
:::

::: solution exr:inc-godel-paper
この論文は、$\mathcal{L}_A$ ではなく、自然数に基づいて構築された型のシステムで機能します。これは、基本符号に $1$ から $13$ までの奇数と、$13$ より上の素数の変数累乗を与えます。シーケンス $n_1, \dots, n_k$ は、指数 $n_i$ を持つ数値 $2^{n_1} \cdot 3^{n_2} \cdots p_k^{n_k}$ を取得します。各符号には少なくとも $1$ の数値があるため、何も失われません。証明は、一連のコードとしてコード化された一連の式です。次に、再帰と有界量化子による以前の定義からの一連の定義が、割り算、素数、およびシーケンスの演算に到達します。変数、公式、代入、公理、直接の結果、および「$x$ は $y$ の証明」という関係が続きます。最後の定義「$y$ は証明可能」は、$x$ に無制限の量化子を追加します。
:::

::: solution exr:inc-smith
D1 は、@sec:inc-statements の最初の項目です。これは、$\mathrm{Prf}_T$ が $\mathsf{Q}$ の $T$ からの派生を表すことのみを使用するため、$\mathsf{Q}$ を含む各 $T$ に当てはまります。 D3 は、$T$ 内で実行される D1 です。これは、$T$ に、真の $\Sigma_1$ の各文が証明可能であることを証明するように要求します。この事実の証明は、式の構築における帰納法であり、$T$ の内部では帰納法スキーマの使用になります。 $\mathsf{Q}$ には帰納公理がありません。これが、@prop:inc-derivability-conditions が $T$ に $\mathsf{PA}$ を含めるように要求する理由です。
:::
