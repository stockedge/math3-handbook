---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:tdeg-m-degrees
1. はい。どちらのセットも決定可能であり、$\emptyset$ も $\mathbb{N}$ も決定可能ではないため、@prop:tdeg-m-order のパート 3 ではそれぞれの方法で削減が行われます。
2. いいえ。$\overline{K} \le_m K \oplus \overline{K}$ by $x \mapsto 2x + 1$ なので、$\overline{K}$ は c.e になります。 by @prop:cenum-union。
3. 削減には、メンバー $b$ と $B$ の非メンバー $c$ が必要です。 $B = \emptyset$ の場合は $b$ はなく、$B = \mathbb{N}$ の場合は $c$ はありません。
:::

::: answer chk:tdeg-creative
1. どちらでもない。生産的なセットは c.e ではなく、両方のセットは c.e です。
2. $p(e) \in \mathrm{Thm}_T$ の場合: $d \in B$ となるため、$T$ は $\alpha(\bar{d})$ だけでなく $\neg \alpha(\bar{d})$ も証明します。
3. 各 $W_{g^k(e)}$ は $Y$ の内側にあるため、$p(g^k(e))$ は $W_{g^k(e)}$ の外側にあり、このセットはすべての $j < k$ に対して $p(g^j(e))$ を保持します。
:::

::: answer chk:tdeg-myhill
1. $h(2n) = 2n + 1$と$h(2n + 1) = 2n$。
2. チェーン$x_0, x_1, \dots$にリピートがないことの証明に使用します。これがないと、チェーンは $h$ の範囲内のサイクルで実行され、ステップは終了しません。
3. いいえ、計算可能な同型写像は $\{ 0 \}$ を $\{ 0, 1 \}$ にマッピングする全単射であり、メンバーが 1 つのセットは 2 つのメンバーを持つセットへの全単射を持たないためです。
:::

::: answer chk:tdeg-simple
1. いいえ: その補数は有限です。
2. バーは $2e = 4$ にあり、$e = 2$ は $4$ より上の数値のみを放棄する可能性があります。 $4$ より上の最小の偶数は $6$ です。
3. はい。 $S \cup F$ は c.e.、その補数 $\overline{S} \setminus F$ は無限で、無限のすべての $W_e$ は $S$ を満たすため、$S \cup F$ を満たす。
:::

::: answer chk:tdeg-degrees
1. はい: $K$ のオラクル プログラムは、同じ質問を $\overline{K}$ に尋ね、答えを逆転させたり、その逆を行ったりします。いいえ: $K$ と $\overline{K}$ は、@sec:tdeg-m-degrees によって m 比較できません。
2. 値 $1 - y$ は、$y \le 1$ 専用のビットです。ステップ 2 のルールでは、$y$ ごとに $y$ とは異なるビットが与えられます。
3. 証拠はそれを示していない。各ビットは、$\emptyset'$ の答えと c.e. で固定されます。 $\emptyset'$の工事は依頼できません。 @sec:tdeg-friedberg-muchnik はこの問題を解決します。
:::

::: answer chk:tdeg-friedberg-muchnik
1. @alg:tdeg-friedberg-muchnik のステップ 3 では、より低い要件の実行は考慮されません。 $R_0$ は、$1$ を $R_1$ の制約 $4$ よりも下に置いたため、$R_1$ の実行が変更された可能性があり、ルールはいずれの場合も $R_1$ を初期化します。
2. $R_i$ の独自のセットを読み取る一部の $R_j$ の拘束 $r_j$ の下にある証人は、$R_j$ が入ったときにその実行を変更する可能性があります。新たな証人はあらゆる制約を超えて存在し、他のいかなる要求もそれを保持しません。
3. $R_0$。優先順位の高い要件はないため、何も初期化されません。
:::

::: answer chk:tdeg-structure
1. はい、@thm:tdeg-sacks と $\mathbf{0} < \mathbf{a}$ によって。
2. いいえ。$\mathbf{a} = \mathbf{0}'$ の場合、C.E.次数 $\mathbf{b} \le \mathbf{0}'$ は両方の下にあり、$\mathbf{b} > \mathbf{0}$ です。
3. はい、$\mathbf{b} = \mathbf{0}'$ の分割定理によります。どちらの部分も厳密に $\mathbf{0}'$ の下にあります。一方の部分が $\mathbf{0}'$ である場合、もう一方の部分はその下にあり、それらは比較可能です。
:::

## 演習

::: solution exr:tdeg-antisymmetric
いいえ。$x \ge 2$ を $f(0) = 1$、$f(1) = 0$、$f(x) = x$ とします。次に、$f$ は 1 対 1 で、$\{ 0 \}$ が $\{ 1 \}$ に、$\{ 1 \}$ が $\{ 0 \}$ に減算されます。セットが異なります。したがって、$\le_m$ は予約注文にすぎず、m 度はクラスです。
:::

::: solution exr:tdeg-k-join
$x \mapsto 2x$ は、$K$ を $K \oplus K$ に短縮します。 @prop:tdeg-m-order のパート 2 と $f = g$ の同一性により、$K \oplus K$ から $K$ への縮小である $h(2x) = h(2x + 1) = x$ が得られます。次に、$x \mapsto 2x + 1$ は $\overline{K}$ を $K \oplus \overline{K}$ に縮約するため、このセットは @prop:cenum-union および @prop:cenum-k-ce によってカバーされません。また、$x \mapsto 2x$ は、$\overline{K}$ を $K \oplus \overline{K}$ の補数に縮約するため、補数は c.e. ではありません。どちらか。
:::

::: solution exr:tdeg-finite-simple
どちらの場合もいいえ。 $S$ が決定可能な場合、$\overline{S}$ は c.e. になります。 (@thm:cenum-complement)。 $\overline{S}$ も無限であれば、それは無限 c.e です。 $\overline{S}$内に設定します。有限集合は決定可能です。
:::

::: solution exr:tdeg-zero-degree
決定可能なセットのオラクル プログラムはそのオラクルを無視できるため、決定可能なセットはセットごとに $\le_T$ になります。 3 つのセットは決定可能であるため、それぞれは $\equiv_T \emptyset$ であり、$\mathbf{0}$ 内にあります。彼らの m 度は $\{ \emptyset \}$、$\{ \mathbb{N} \}$、そして 3 番目の度 (@prop:tdeg-m-order のパート 3 による) です。
:::

::: solution exr:tdeg-m-not-one
$x \ne 0$ の $f(0) = 0$ および $f(x) = 2$ は、$\{ 0 \}$ を $\{ 0, 1 \}$ に削減します。 $x \ge 2$ の $g(0) = g(1) = 0$ および $g(x) = 1$ は、$\{ 0, 1 \}$ を $\{ 0 \}$ に削減します。 $\{ 0, 1 \}$ を $\{ 0 \}$ に 1 対 1 に縮約すると、$0$ と $1$ が $\{ 0 \}$ の 2 つの異なるメンバーにマップされます。
:::

::: solution exr:tdeg-diagonal-creative
$D = \{ e : \varphi_e(e) = 0 \}$ にしましょう。つまり、$e$ で $P_e$ を実行し、出力 $0$ を待ちます。 s-m-n 定理により、$P_{g(e)}$ が任意の入力で $e$ 上で $P_e$ を実行し、$0$ を出力するような合計計算可能な $g$ が存在します。次に、$\varphi_{g(e)}(g(e)) = 0 \iff e \in K$、つまり $K \le_m D$ です。 @prop:tdeg-k-creative のパート 2 は、$D$ をクリエイティブにします。
:::

::: solution exr:tdeg-productive
$\overline{K}$ は、@prop:tdeg-k-creative のパート 1 によって生産的です。 s-m-n 定理により、$g$ は、任意の入力で $P_{g(e)}$ が $e$ で $P_e$ を実行するようになります。次に、$e \in K$ の場合は $W_{g(e)} = \mathbb{N}$、そうでない場合は $W_{g(e)} = \emptyset$ となるため、$g$ は $\overline{K}$ を $E$ に削減します。 $h$ では、$x$ 上の $P_{h(e)}$ が $e$ 上の $P_e$ を $x$ ステップ実行し、実行が停止した場合はループし、停止していない場合は停止します。 $e \notin K$ の場合、合計は $\varphi_{h(e)}$ になります。 $t$ ステップの後に $P_e$ が $e$ で停止した場合、$\varphi_{h(e)}(x)$ は $x \ge t$ に対して未定義になります。したがって、$h$ は $\overline{K}$ を $\mathrm{Tot}$ に短縮します。 @prop:tdeg-k-creative のパート 2 で証明が終了します。
:::

::: solution exr:tdeg-join-lub
$A \le_T A \oplus B$: $x \in A$ を決定するには、$2x$ について質問します。同様に$B \le_T A \oplus B$ by $2x + 1$。 $A, B \le_T C$にしましょう。オラクル $C$ で $z \in A \oplus B$ を決定するには、$z = 2x$ または $z = 2x + 1$ と書き込み、$A$ または $B$ のオラクル プログラムを $x$ 上で実行します。ということで$A \oplus B \le_T C$。これは、$\deg(A) \vee \deg(B)$ が次数において $A$ と $B$ の選択に依存しないことも示しています。
:::

::: solution exr:tdeg-simple-intersection
$S_1 \cap S_2$ は c.e.: 両方のセットをリストし、両方のリストに出現した場合にそれぞれの番号を取得します。その補数には $\overline{S_1}$ が含まれるため、無限になります。 $W_e$ を無限大とします。 $W_e \cap S_1$ が有限集合 $F$ である場合、$W_e \setminus F$ は無限集合になります。 $\overline{S_1}$内に設定します。したがって、$W_e \cap S_1$ は無限の c.e. です。設定すると、$S_2$を満たします。したがって、$W_e$ は $S_1 \cap S_2$ と一致します。
:::

::: solution exr:tdeg-above-uncountable
$\mathbf{a} = \deg(A)$ にしましょう。それぞれ $X \subseteq \mathbb{N}$、$A \le_T A \oplus X$、つまり $\deg(A \oplus X) \ge \mathbf{a}$ です。あと$X \le_T A \oplus X$。したがって、@prop:tdeg-uncountable により、可算多数の $X$ に対してのみ、各次数 $\mathbf{d}$ は $\deg(A \oplus X)$ になります。 $\mathbf{a}$ よりも可算多くの度数だけが上にある場合、すべての $X$ の集合は、@thm:cantor-power-set および @prop:card-countable-union に対して、可算集合の可算和集合になります。
:::

::: solution exr:tdeg-injury-bound
$R_i$ は各証人に対して最大 1 回だけ行動します。新しい監視は初期化後にのみ取得され、それは $R_j$ と $j < i$ が動作する場合にのみ発生します。すべての $i$ に対して、$R_i$ は最大 $2^i$ 回作用することを帰納法によって示します。 $i \ge 0$ とし、これがすべての $j < i$ に当てはまると仮定します。この場合、$R_i$ には最大でも $1 + \sum_{j < i} 2^j = 2^i$ の証人が存在するため、最大で $2^i$ 回動作します。 $i = 0$ の場合、合計は空であり、$R_0$ は最大 1 回のみ動作します。 @sec:tdeg-friedberg-muchnik、$R_0, \dots, R_3$ の実行中に、$1$、$2$、$3$、$2$ 回動作します。
:::

::: solution exr:tdeg-independent
要件 $R_n$: $\chi_{A_i} \ne \varphi^{A_j}_e$ を使用します。ここで、$n$ は、ペアリング関数 (@alg:rgm-pair) によって、トリプル $(i, j, e)$ と $i \ne j$ をコード化します。 $k$ ごとに文字列 $\sigma_k$ を保持します。すべては空から始まり、各ステップで空でないものは有限の数だけです。ステップ $n$ で、$x = |\sigma_i|$ にして、$\sigma_j$ を拡張する $\tau'$ に $\varphi^{\tau'}_e(x)$ が定義されているかどうかを $\emptyset'$ に尋ねます。次に、@alg:tdeg-kleene-post のように動作します。$\sigma_i$ を独自の文字列として、$\sigma_j$ をもう 1 つの文字列として使用します。各 $i$ は無限に多くの要件の独自のインデックスであるため、$\sigma_i$ は際限なく増加します。 @thm:tdeg-kleene-post の証明は、$R_n$ が満たされ、各 $A_i \le_T \emptyset'$ が満たされていることを示します。
:::

::: solution exr:tdeg-relative
@alg:tdeg-kleene-post と同様に $A_0$ と $B_0$ を構築しますが、対戦相手は $\varphi^{C \oplus \tau}_e$ とします。このような実行では、$2z$ に関する質問は $C$ の答えを取得し、$2z + 1$ に関する質問は $\tau(z)$ を取得します。ステップ 1 の質問は、$\exists \tau' \, \exists t \, D$ という形式になり、$D$ は $C$ で決定可能になります。したがって、これらの質問のセットは ce です。 $C$ で、$C'$ は @thm:ahier-jump のパート 3 で答えます。 $A = C \oplus A_0$と$B = C \oplus B_0$としましょう。次に$C \le_T A \le_T C'$と$C \le_T B \le_T C'$。 $A \le_T B$ の場合、$e$ の要件に対して、一部の $e$ については $\chi_{A_0} = \varphi^{C \oplus B_0}_e$。 $B \le_T A$のケースも同様です。
:::

::: solution exr:tdeg-effective-inseparable
s-m-n 定理により、$x$ 上の $P_{q(a, b)}$ が $W_a$ と $W_b$ を順番にリストし、$x$ を待つような合計計算可能な $q$ が存在します。 $x$ が $W_a$ に最初に出現する場合は、$1$ を出力します。最初に $W_b$ がある場合は、$0$ が出力されます。 $d = q(a, b)$にしましょう。 $d$ が最初に $W_a$ に出現した場合、次に $\varphi_d(d) = 1$、つまり $d \in B \subseteq W_b$ が $W_a \cap W_b = \emptyset$ に対して出現します。 $d$ が最初に $W_b$ に出現すると、次に $\varphi_d(d) = 0$ となり、したがって $d \in A \subseteq W_a$ となり、やはり矛盾します。ということで$d \notin W_a \cup W_b$。決定可能な $D$ に $A \subseteq D$ と $B \cap D = \emptyset$ があった場合、$W_a = D$ と $W_b = \overline{D}$ (@thm:cenum-complement) を取得します。次に $q(a, b) \notin D \cup \overline{D} = \mathbb{N}$ ですが、これは false です。
:::

::: solution exr:tdeg-post1944
$S$ を超単純にしてみましょう。無限の c.e. を仮定します。 set $W_e$ は $\overline{S}$ の中にあります。 $D_n$ には、$W_e$ のリストの $n$ 番目の番号を保持させます。これらのシングルトンは互いに素であり、$n$ から計算可能であり、すべてが $\overline{S}$ を満たすが、これは不可能である。したがって、$S$ はシンプルです。 Post は、$K$ は真理値表で超単純集合に還元できないため、超単純集合は tt-complete ではないことを示しました。チューリング縮小は開いたままにした。
:::

::: solution exr:tdeg-friedberg1957
また、フリードバーグは各要件に一度に 1 人の証人を与え、インデックスによって要件を順序付けします。現在のオラクルでの実行で出力 $0$ が得られると、証人はセットに入ります。優先度の低い要件では、実行で求められた数を超える新しい証人が取得されるため、実行は維持されます。 [@soare1987]の現代形を踏襲した@alg:tdeg-friedberg-muchnikです。
:::

::: solution exr:tdeg-compute
1. $74$ アクションがあり、最後のアクションは $R_{99}$ によるステージ $100$ で、証人 $107$ と $108$ を使用します。要件が損なわれることはありません。 $R_i$ の各アクションは、$i + 1$ ステージで行われます。これは、$R_i$ が証人を持つ最初のステージであり、Go テストがこれをチェックします。したがって、アクションは優先順位に従って行われ、下位のものが動作した後には要件は動作しません。
2. $78$ アクションがあります。 `Wait` は、オラクルがメンバー $y \ge x$ を取得した後でのみ出力 $0$ を提供するため、$R_0$ と $R_1$ は遅く動作します。 @sec:tdeg-friedberg-muchnik と同様に、$R_1$ は 1 回、$R_2$ は 2 回、$R_3$ は 1 回負傷しています。
:::

::: solution exr:tdeg-lean
```lean
open Computability in
example (f g : ℕ →. ℕ) (hf : Partrec f) (hg : Partrec g) : f ≡ᵀ g :=
  ⟨partrec_iff_forall_turingReducible.mp hf g, partrec_iff_forall_turingReducible.mp hg f⟩
```

`partrec_iff_forall_turingReducible` は、すべての $g$ に対して $f \le_T g$ の場合にのみ、$f$ が部分帰納的であると述べています。 `TuringEquivalent` は $f \le_T g$ と $g \le_T f$ の関係であるため、2 つの縮小のペアがそれを証明します。したがって、すべての部分再帰関数には `TuringDegree` が 1 つあり、最小の 1 つは $\mathbf{0}$ です。
:::
