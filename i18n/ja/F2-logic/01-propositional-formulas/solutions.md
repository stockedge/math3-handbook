---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:plf-formulas
1. $p$、$q$、$(p \vee q)$、$\neg (p \vee q)$、$\neg p$、$\neg q$、$(\neg p \wedge \neg q)$、$(\neg (p \vee q) \leftrightarrow (\neg p \wedge \neg q))$。
2. $\neg \neg p$ と $(p \to (q \to p))$ は式です。 $(\neg p)$ は括弧で始まりますが、バイナリ接続詞がありません。 $((p \vee q)$ には左括弧が 2 つと右括弧が 1 つあり、各式にはそれぞれ同じ数の括弧があります (@lem:plf-parenthesis-count)。
3. これは、文字列 $(p \to q)$ に関するメタ言語のステートメントです。それは本当です。
:::

::: answer chk:plf-unique-readability
1. ルートは $\leftrightarrow$、主要接続詞です。その左側の子は $\neg$ で、$\vee$ の上、葉 $p$ および $q$ の上にあります。その右側の子は $\wedge$、$\neg$、$p$、および $\neg$、$q$ です。
2. $(\neg (p \to q) \vee p)$ に沿って、各シンボルの後のカウントは $1, 1, 2, 2, 2, 2, 1, 1, 1, 0$ です。
3. $\to \wedge p q \neg r$。文字列 $\leftrightarrow \neg p \vee q \neg r$ は、$\neg p \leftrightarrow (q \vee \neg r)$ と読み取られます。
:::

::: answer chk:plf-induction
1. 部分式は、$((p \to q) \to (\neg p \vee r))$、$(p \to q)$、$(\neg p \vee r)$、$\neg p$、$p$、$q$、$r$ の合計 7 つです。深さは 3、長さは 14 です。
2. $b = 3$ のバイナリ接続詞と $m = 3$ の否定があるため、長さは $4 \cdot 3 + 3 + 1 = 16$ となり、変数は 4 回出現します。シンボルを数えると同じになります。
3. アトミック $\alpha$、$n(\neg \psi) = n(\psi) + 1$、および $n((\psi \circ \chi)) = n(\psi) + n(\chi)$ の場合は $n(\alpha) = 0$。
:::

::: answer chk:plf-valuations
1. $p \to q$ は 0、$\neg p$ は 0、$\neg p \vee r$ は 0、ルートは $0 \to 0 = 1$ を取得します。
2. 変数は $p_1$、$p_2$、$p_3$ であるため、テーブルには 8 行があります。
3. $\varphi = p$には$\overline{v}(\varphi) = 1 \neq 0 = \overline{w}(\varphi)$があります。式 $p \vee q$ には $p$ が含まれており、両方の値が 1 になります。
:::

::: answer chk:plf-consequence
1. どちらも満足できるものではありません。最初の例では、$\neg p$ と $\neg q$ は $p = q = 0$ を強制法し、その後、$p \vee q$ は 0 になります。2 番目の例では、$\neg r$ は $r = 0$ を強制法し、次に $p \to r$ と $q \to r$ は $p = q = 0$ を強制法し、$p \vee q$ は 0 になります。
2. $p \vee q, \neg p \models q$ は成立します: $p \vee q$ が 1 で $p$ が 0 の場合、$q$ は 1 です。 $p \to q \models q \to p$ は失敗します: $p = 0$、$q = 1$ は $p \to q$ を満たし、$q \to p$ に値 0 を与えます。
3. 各 $v$ は $p \vee \neg p$ に値 1 を与えるため、$\neg (p \vee \neg p)$ には値 0 が与えられます。したがって、$\{\neg (p \vee \neg p)\}$ は満足できず、@prop:plf-consequence-unsat と $\Gamma = \varnothing$ は $\models p \vee \neg p$ を与えます。
:::

::: answer chk:plf-substitution
1. $((\neg q \to q) \vee \neg \neg q)$、および$((q \to p) \vee \neg q)$。
2. $(p \to (r \wedge s)) \vee ((r \wedge s) \to p)$。
3. $\neg (p \to q) \equiv \neg (\neg p \vee q) \equiv \neg \neg p \wedge \neg q \equiv p \wedge \neg q$、@prop:implication-as-or による、ド モルガンの法則 (@prop:de-morgan-logic) および二重否定 (@prop:stmt-laws)、それぞれ @prop:plf-replacement。
:::

::: answer chk:plf-counting
1. $2^{2^3} = 256$。ちょうど 1 つの行に値 1 がある関数は、その行によって固定されるため、8 つあります。
2. $T_4 = T_0 T_3 + T_1 T_2 + T_2 T_1 + T_3 T_0 = 5 + 2 + 2 + 5 = 14$。 $T_3$ の 5 つの式は、$(((p \wedge p) \wedge p) \wedge p)$、$((p \wedge (p \wedge p)) \wedge p)$、$((p \wedge p) \wedge (p \wedge p))$、$(p \wedge ((p \wedge p) \wedge p))$、$(p \wedge (p \wedge (p \wedge p)))$ です。
3. $2^{20} = 1\,048\,576$ 行はそれぞれ 1 マイクロ秒、つまり約 1 秒です。
:::

## 演習

::: solution exr:plf-is-formula
1. 式：$p, q, r, (q \vee r), (p \wedge (q \vee r))$。
2. 数式ではありません。 $\neg$ で始まるので、$\psi = (p) \to q$ の場合は $\neg \psi$ になります。この文字列は括弧で始まるため、$(\theta \circ \chi)$ となり、右括弧で終わります。 $q$で終わります。
3. 数式ではありません。 $(\psi \circ \chi)$ の場合、$\psi$ と $(p \to q)$ は両方とも 2 番目のシンボルから始まる式になるため、$\psi = (p \to q)$ by @cor:plf-no-prefix となります。次の記号は、二項接続詞ではなく、右括弧になります。
4. 式：$p, \neg p, q, \neg q, \neg \neg q, (\neg p \leftrightarrow \neg \neg q)$。
5. 数式ではありません。 $(\psi \circ \chi)$ の場合、$\psi$ は変数 $p$ で始まるため、$\psi = p$ by @lem:plf-forms になります。次に $\circ = \wedge$、$\chi = q \wedge r$ です。これは変数で始まり、複数のシンボルが含まれます。
6. 数式ではありません。$\bot$ で始まるため、アトミックになりますが、2 つのシンボルがあります。
:::

::: solution exr:plf-trees
1. メイン接続 $\wedge$、$p \to q$ および $q \to p$ のツリーの上。深さ 2. サブ式: 式、$(p \to q)$、$(q \to p)$、$p$、$q$。五。
2. メイン接続 $\neg$;次に、$\neg$、$\vee$、そして $q$ を介して $p$ と $\neg$ を残します。深さ 4。サブ式: $\neg \neg (p \vee \neg q)$、$\neg (p \vee \neg q)$、$(p \vee \neg q)$、$p$、$\neg q$、$q$。六。
3. メイン接続$\vee$。左側の部分 $((p \wedge q) \wedge r)$ と右側の部分 $\neg (p \to \bot)$ の深さは 2 であるため、深さは 3 になります。九。
:::

::: solution exr:plf-evaluate
1. $p \to q$ は 0、$q \to r$ は 1 であるため、値は 1 になります。
2. $\neg r$ は 0、$q \vee \neg r$ は 0、$p \leftrightarrow 0$ は 0、値は 1 です。
3. $p \wedge q$ は 0 であるため、$(p \wedge q) \to r$ は 1 です。 $q \to r$ は 1 であるため、$p \to (q \to r)$ は 1 です。値は $1 \leftrightarrow 1 = 1$ です。実際、この公式はトートロジーです。
:::

::: solution exr:plf-tautologies
1、2、3、5、6 はトートロジーです。 2 の場合、値 0 には $p = 0$ および $(p \to q) \to p$ が 1 に等しい必要があります。ただし、$p = 0$ の場合、$p \to q$ は 1 であるため、$(p \to q) \to p$ は $1 \to 0 = 0$ になります。式 4 はトートロジーではありません。$p = 1$、$q = 0$ は $1 \to 0 = 0$ を与えます。
:::

::: solution exr:plf-smallest-set
1. 式のセットには原子式が含まれており、$\psi$ と $\chi$ が式である場合、$\neg \psi$ と $(\psi \circ \chi)$ も同様です。構築シーケンスを結合し、新しい文字列を追加します。次に、$S$ を閉じます。式の帰納法により、各式は $S$ になります。アトミックなものはそのままで、ルールは $S$ を維持します。したがって、数式のセットは閉じており、各閉セット内にあり、すべての閉セットの共通部分になります。
2. $L(\sigma)$ を左括弧の数、$B(\sigma)$ を 2 項接続詞の数とします。原子式には $L = B = 0$ があります。文字列 $\neg \sigma$ には、$\sigma$ の $L$ および $B$ が含まれています。文字列 $(\sigma \circ \tau)$ には、$L = L(\sigma) + L(\tau) + 1$ と $B = B(\sigma) + B(\tau) + 1$ があります。つまり、$L = B$ が閉じられているセットで、パート 1 までに各式が含まれています。文字列 $(p)$ には $L = 1$ と $B = 0$ があり、$((p \wedge q))$ には $L = 2$ と $B = 1$ があります。
:::

::: solution exr:plf-recursion-parts
$Y$ を、式 $\varphi$ と $x \in X$ を含むペア $(\varphi, x)$ のセットとする。 $Y$ の値を使用して @thm:plf-recursion-formulas を適用します: $a'(\alpha) = (\alpha, a(\alpha))$、$g'_\neg((\psi, x)) = (\neg \psi, h_\neg(\psi, x))$、および $g'_\circ((\psi, x), (\chi, y)) = ((\psi \circ \chi), h_\circ(\psi, \chi, x, y))$。それが与える関数を $G$ とします。 $\varphi$ の帰納法により、$G(\varphi)$ の最初のエントリは $\varphi$ になります。したがって、$F(\varphi)$ が $G(\varphi)$ の 2 番目のエントリである場合、$F(\neg \psi) = h_\neg(\psi, F(\psi))$ となり、$\circ$ についても同様です。一意性とは、定理の場合と同様に、数式に対する帰納法です。 $\operatorname{Sub}$ の場合は、$h_\neg(\psi, A) = \{\neg \psi\} \cup A$ と $h_\circ(\psi, \chi, A, B) = \{(\psi \circ \chi)\} \cup A \cup B$ を使用してください。
:::

::: solution exr:plf-consequence-both
1. $\Gamma$ が満たされない場合、チェックする割り当てがないため、両方の主張が成立します。 $v$ が $\Gamma$ を満たす場合、2 つの主張から $\overline{v}(\varphi) = 1$ と $\overline{v}(\neg \varphi) = 1$ が得られますが、両方が成り立つことはありません。
2. $\Delta$ を満たす割り当ては $\Gamma$ を満たすため、$\varphi$ も満たします。
3. $v$ が $\Gamma$ を満たすようにします。次に、$\overline{v}(\varphi) = 1$、したがって、$v$ は $\Gamma \cup \{\varphi\}$、および $\overline{v}(\psi) = 1$ を満たします。
4. 両方の値が 1 の場合、$\overline{v}(\varphi \wedge \psi) = \min(\overline{v}(\varphi), \overline{v}(\psi))$ は正確に 1 です。例として、$\Gamma = \varnothing$、$\varphi = p$、および $\psi = \neg p$ を取り上げます。$\models p \vee \neg p$ ですが、$p$ も $\neg p$ もトートロジーではありません。
:::

::: solution exr:plf-depth
1. $\varphi$ の誘導により。アトミック $\varphi$、$\ell = 1 = 2^{2} - 3$ の場合。 $\neg \psi$、$d(\psi) = d - 1$の場合は$\ell = 1 + \ell(\psi) \leq 1 + 2^{d+1} - 3 \leq 2^{d+2} - 3$。 $(\psi \circ \chi)$ の場合、両方の部分の深さは最大 $d - 1$ であり、境界は深さとともに増加するため、$\ell \leq 3 + 2(2^{d+1} - 3) = 2^{d+2} - 3$ になります。
2. アトミック $\varphi$、$0 \leq 0$ の場合。 $\neg \psi$、$d = d(\psi) + 1 \leq \ell(\psi) = \ell - 1$用。 $(\psi \circ \chi)$、$d = \max(d(\psi), d(\chi)) + 1 \leq \max(\ell(\psi), \ell(\chi)) \leq \ell - 1$、$\ell = \ell(\psi) + \ell(\chi) + 3$以降。
3. パート 1 の等価性: 同じ計算による長さ $2^{d+2} - 3$ の $\varphi_0 = p$ と $\varphi_{d+1} = (\varphi_d \wedge \varphi_d)$。パート 2 の等価性: $p$ と $d$ シンボル $\neg$ が前にあります。
:::

::: solution exr:plf-equivalences
1. $p$ と $q$ が同じ値の場合、両辺は正確に 1 になります。
2. $p$ と $q$ の値が異なる場合、両側は正確に 1 になります。
3. モジュロ 2、$a \leftrightarrow b = 1 + a + b$。したがって、両側は$p + q + r \pmod 2$です。
4. $p = 0$、$r = 0$では左側が1、右側が$(0 \to q) \to 0 = 1 \to 0 = 0$となります。
:::

::: solution exr:plf-count-neg-and
接続詞のない式は、$p$ または $q$ です。 @thm:plf-unique-readability により、$k \geq 1$ 接続詞を使用した式は、$k - 1$ 接続詞の $\psi$ を使用した $\neg \psi$、または 1 つの $i$ に対して $i$ および $k - 1 - i$ 接続詞を使用した $(\psi \wedge \chi)$ のいずれかになり、これらのケースは重複しません。これにより、再帰が得られ、$N_1 = 6$、$N_2 = 30$、$N_3 = 186$、$N_4 = 1290$ となります。パッケージの Go テストは、数式をリストすることによってこれらの数値をチェックします。
:::

::: solution exr:plf-readability-by-count
1. $\circ$ の前の部分は $(\psi$ で、カウントは $1 + c(\psi) = 1$ です。 $\psi$ 内のバイナリ接続子は $(\tau$ に続きます。ここで、$\tau$ は、$\psi$ の空ではない適切な初期セグメントです。数式では、$\neg$ の後に二項接続詞が続くことはありません。そのため、$\tau$ は $\neg$ だけで構成されるわけではありません。したがって、$c(\tau) \geq 1$ by @lem:plf-parenthesis-count、カウントは少なくとも 2 です。 $\chi$ 内のバイナリ結合子は、同様にカウント $1 + c(\tau') \geq 2$ で $(\psi \circ \tau'$ に続きます。
2. $(\psi \circ \chi) = (\psi' \circ' \chi')$ にしましょう。最初の読み取りのパート 1 により、そのメイン接続詞はカウント 1 の唯一のバイナリ接続詞です。 2 番目の読み取りのパート 1 により、$\circ'$ はカウント 1 を持ちます。 したがって、$\circ'$ は、$\circ$、次に $\psi = \psi'$ および $\chi = \chi'$ と同じ出現になります。
3. 式を左から読んで数えてください。最初のシンボルが $\neg$ の場合、主接続詞は $\neg$ です。それ以外の場合、メイン接続詞は、カウントが 1 である間に最初に一致したバイナリ接続詞です。
:::

::: solution exr:plf-replacement-direct
$v$ を $\overline{v}(\psi) = \overline{v}(\psi')$ で修正し、$\overline{v}(\chi[\psi/p]) = \overline{v}(\chi[\psi'/p])$ を $\chi$ の帰納法で証明します。 $\chi = p$ の場合、これが前提です。別のアトミック $\chi$ の場合、両側は $\overline{v}(\chi)$ です。この手順は、$\overline{v}$ の再帰に従います。 $\psi \equiv \psi'$ の場合、各 $v$ には $\overline{v}(\psi) = \overline{v}(\psi')$ があり、@prop:plf-replacement になります。 $\Gamma \models \psi \leftrightarrow \psi'$の場合、$\Gamma$を満たす$v$にはそれぞれ$\overline{v}(\psi) = \overline{v}(\psi')$があるので、$\chi[\psi/p] \leftrightarrow \chi[\psi'/p]$を満たします。
:::

::: solution exr:plf-polish
1. 数式の帰納法によって。アトミック式には重み 1 があり、空ではない適切な初期セグメントはありません。 $\neg \psi$ の場合、重みは $0 + 1$ で、空でない適切な初期セグメントは、重み 0 の $\neg$、または $w(\tau) \leq 0$ を伴う $\neg \tau$ です。 $\circ \psi \chi$ の場合、重みは $-1 + 1 + 1 = 1$ で、空ではない適切な初期セグメントは $\circ$ (重み $-1$)、$\circ \tau$ (重み最大 $-1$)、$\circ \psi$ (重み 0)、および $\circ \psi \tau'$ (重み最大 0) です。
2. ポーランド語形式の適切な初期セグメントの重みは最大 0 なので、重み 1 のポーランド語形式ではありません。 次に、@thm:plf-unique-readability の証明が実行されます。最初のシンボルが形式を決定し、$\circ \psi \chi = \circ \psi' \chi'$ では、$\psi$、$\psi'$ の一方が他方の初期セグメントであるため、$\psi = \psi'$ および $\chi = \chi'$ になります。
3. $\sigma$の長さの強力な誘導によって。重み 1 の 1 つのシンボルの文字列は、変数または $\bot$ です。それ以外の場合、最初のシンボル $s$ の重みは最大でも 0 です。$s = \neg$ の場合、残りのシンボルは重み 1 で同じプロパティを持つため、仮説によればポーランド語形になります。 $s$ がバイナリ接続子の場合、残りの初期セグメントの重みは 0 から始まり、シンボルごとに最大 1 ずつ増加し、2 で終了します。残りを $\tau \rho$ として書き込みます。ここで、$\tau$ は重み 1 の最も短い初期セグメントです。その場合、$\tau$ と $\rho$ は両方とも重み 1 とプロパティを持っているため、ポーランド語形式です。 $s \tau \rho$。
:::

::: solution exr:plf-catalan
1. @exr:plf-polish によると、このプロパティを持つ文字列はポーランド語形式であり、独自の可読性により、それぞれが 1 つの式から来ています。 $n$ 接続詞を使用した $p$ および $\wedge$ の式には、@ex:plf-length による $p$ の $n + 1$ 回の出現があります。
2. 文字列を反転します。重み 1 の文字列は、その反転部分に正の重みの空ではない初期セグメントがすべて含まれている場合に適しています。したがって、合計が 1 である数値 $\pm 1$ のシーケンス $y_1, \dots, y_N$ が、すべての部分和が正で正確に 1 回転することを示すだけで十分です。 $P_k = y_1 + \dots + y_k$ とし、$y_k$ を周期 $N$ で繰り返すと、$P_{k+N} = P_k + 1$ になります。位置 $i$ の後に開始される回転 ($0 \leq i < N$ の場合) は、$i < k \leq i + N$ の部分和 $P_k - P_i$ を持ちます。 $i < k < N$ の場合は $P_i < P_k$、$0 \leq j \leq i$ の場合は $P_i \leq P_j$ の場合、それらはすべて正になります。したがって、$i$ は、$P$ が最小値をとる $\{0, \dots, N - 1\}$ の最後のインデックスでなければならず、そのようなインデックスは 1 つだけ存在します。
3. $n$ と $n + 1$ には共通の因数がないため、$n$ シンボル $\wedge$ および $n + 1$ シンボル $p$ の文字列は、$2n + 1$ 異なる回転を持ちます。したがって、$\binom{2n+1}{n}$ 文字列は、それぞれ 1 つの適切な文字列を持つ $2n + 1$ と $T_n = \frac{1}{2n+1} \binom{2n+1}{n} = \frac{(2n)!}{n! \, (n+1)!} = \frac{1}{n+1} \binom{2n}{n}$ のグループに分類されます。
:::

::: solution exr:plf-iff-parity
1. モジュロ 2、$1 - a \equiv 1 + a$ および $(a \leftrightarrow b) \equiv 1 + a + b$。変数の場合、式は $c = 0$ で成り立ちます。 $\neg \psi$ および $(\psi \leftrightarrow \chi)$ の場合、定数は 1 ずつ増加し、カウント $n_p$ が加算されるため、式は引き継がれます。
2. $\bot$ がない場合、@ex:plf-length は、$\leftrightarrow$ が $\sum_p n_p - 1$ 回発生することを示します。各 $n_p$ が偶数の場合、値は各 $v$ の $c$、および $c \equiv 1 + (\text{number of } \neg)$ になります。これは、$\neg$ が偶数回発生する場合に正確に 1 になります。逆に、$\varphi$ をトートロジーとします。すべての値が 0 の代入では $c \equiv 1$ が得られ、1 つの変数 $p$ の値を変更すると値が $n_p$ だけ変更されるため、各 $n_p$ は偶数になります。その後、前と同様に、$\neg$ が偶数回発生します。
3. 1 つ目はトートロジーです。$p$ と $q$ はそれぞれ 2 回出現しますが、$\neg$ は出現しません。 $q$ が 1 回発生するため、2 番目はそうではありません。
:::

::: solution exr:plf-post
1. $(p \vee p) \to p$ は $\neg (p \vee p) \vee p$ で、$p = 1$ および $p = 0$ の場合は 1 です。 2 番目、3 番目、4 番目の公理は、順序を問わず、その部分の 1 つが 1 である場合、論理和は 1 になるため成り立ちます。 5 番目の値の 0 には、$q \to r = 1$、$p \vee q = 1$、および $p \vee r = 0$ が必要です。次に、$p = r = 0$、つまり $q = 1$、そして $q \to r = 0$ と矛盾します。
2. 置換により、@prop:plf-substitution によるトートロジーが維持されます。 $\varphi$ と $\varphi \to \psi$ がトートロジーである場合、それぞれの $v$ には $\overline{v}(\varphi) = 1$ と $\overline{v}(\varphi \to \psi) = 1$ があるため、$\overline{v}(\psi) = 1$ になります。導出の長さに関する帰納法により、各定理はトートロジーになります。
3. $\varphi$ と $\neg \varphi$ が両方の定理である場合、どちらもトートロジーになりますが、$\overline{v}(\neg \varphi) = 1 - \overline{v}(\varphi)$ になります。式 $p$ はトートロジーではないため、定理ではありません。
:::

::: solution exr:plf-frege
1. $a \to (b \to a)$ の場合、値 0 には $a = 1$ と $b \to a = 0$ が必要なので、$a = 0$ になります。 2 番目の場合、値 0 には $c \to a = 0$ からの $c = 1$ および $a = 0$ が必要です。最初の前提に反して、$c \to b = 1$ は $b = 1$ となり、$c \to (b \to a) = 1 \to 0 = 0$ になります。 3 番目の場合、値 0 には $b = 1$、$d = 1$、$a = 0$ が必要で、その後 $d \to (b \to a)$ は 0 になります。4 番目は対偶 (@prop:contrapositive) で、最後の 2 つは二重否定です。
2. 各条件文は、後件と前件をストロークで結ばれた 2 本の線上に置くため、描画が形成ツリーとなり、ページ上の位置が括弧の役割を果たします。
3. $\varphi \wedge \psi \equiv \neg (\varphi \to \neg \psi)$、$\varphi \vee \psi \equiv \neg \varphi \to \psi$、$\varphi \leftrightarrow \psi \equiv \neg ((\varphi \to \psi) \to \neg (\psi \to \varphi))$、$\bot \equiv \neg (p \to p)$。各ステップの @prop:plf-replacement を使用した式の帰納法により、各式は $\neg$ および $\to$ の式と同等になります。
:::

::: solution exr:plf-compute-table
1. 表は @exr:plf-tautologies と一致します。
2. カウントは $n$ ごとに $2^{n-1}$ です。 @exr:plf-iff-parity、$\overline{v}(\varphi_n) \equiv (n - 1) + v(p_1) + \dots + v(p_n) \pmod 2$、および $2^n$ 割り当てのちょうど半分によって、各パリティが与えられます。
3. 時間は $n 2^n$ のように増加します。$n$ の 2 の各ステップは約 4 倍になります。$n = 20$ から $n = 40$ までの係数は約 $2 \cdot 2^{20}$、つまり 200 万です。 $n = 20$ では 1 秒かかるテーブルは、$n = 40$ では約 24 日かかります。
:::
