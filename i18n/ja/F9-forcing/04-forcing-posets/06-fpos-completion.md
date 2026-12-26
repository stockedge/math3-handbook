---
title: ポセットの完全なブール代数
---

ポセットの条件は、一般的なオブジェクトについて何かを伝えます。このセクションでは、彼らが一緒に言えることをすべて追加します。その結果、完全なブール代数が得られます。

## 9つの条件から言えること

$g: 2 \to 2$ を $\operatorname{Fn}(2, 2)$ が記述する関数とします。使用可能な関数は $00$、$01$、$10$、$11$ の 4 つです。各条件では一部が許可されます。たとえば、$0{\cdot}$ は $\{00, 01\}$ を許可し、$01$ は $\{01\}$ のみを許可します。 9 つの条件により、$\{00, 01, 10, 11\}$ の 15 の空でないサブセットのうち 9 つが得られます。つまり、完全なセット、2 つの要素を含む 4 つのセット、および 1 つの要素を含む 4 つのセットです。 6セットが欠品しています。たとえば、$\{00, 11\}$ は「2 つの値が等しい」というステートメントです。これを示す条件はありませんが、「$00$ または $11$」はこれを示します。

6 つの欠損集合と空の集合を追加すると、4 つの要素を含む集合の 16 個の部分集合すべての代数が得られます。 9 つの条件がその中に*密集*しています。空ではない各セットには、何らかの条件のセットが含まれています。

## 完全なブール代数

F2 (@def:bool-algebra) のように、$a \le b \iff a \wedge b = a$ の順序でブール代数を使用します。 $a$ の補数として $\neg a$ と書きます。

::: definition def:fpos-complete-algebra (完全なブール代数)
**完全なブール代数**は、各集合 $S \subseteq B$ が最小上限 $\bigvee S$ と最大下限 $\bigwedge S$ を持つブール代数 $B$ です。 $B$ の非ゼロ要素のセットを $B$ の順序で $B^+$ と書きます。
:::

セット $B^+$ は、最大の要素 1 を持つ強制法ポーズセットです。 2 つの要素 $a, b \in B^+$ は、$a \wedge b \ne 0$ の場合にのみ互換性があります。無限結合には 1 つの法則が必要です。
$$ a \wedge \bigvee S = \bigvee \{a \wedge s : s \in S\} . $$
左側はすべての $a \wedge s$ の上限です。 $u$ をそれらの上限とします。 $s \in S$ の場合は、$s = (a \wedge s) \vee (\neg a \wedge s) \le u \vee \neg a$ があります。つまり、$\bigvee S \le u \vee \neg a$、および$a \wedge \bigvee S \le a \wedge u \le u$です。

$B^+$ では互換性から順序を読み取ることができます。 $a \not\le b$ の場合、$a \wedge \neg b$ は $a$ より下の非ゼロ要素であり、$b$ と互換性がありません。多くのポセットが同じプロパティを持っています。

::: definition def:fpos-separative (分離のポーズセット)
$p \not\le q$ を含むすべての $p, q \in \mathbb{P}$ に対して、$r \perp q$ を含む $r \le p$ が存在する場合、強制法ポーズセット $\mathbb{P}$ は **分離ポーズセット** です。
:::

::: example ex:fpos-separative (分離かどうか)
$J$ に少なくとも 2 つの要素がある場合、$\operatorname{Fn}(I, J, \kappa)$ は分離されます。 $p \not\supseteq q$ にして、$(i, j) \in q \setminus p$ を取ります。 $i \in \operatorname{dom}(p)$の場合は$p \perp q$。そうでない場合、$r = p \cup \{(i, j')\}$ と $j' \ne j$ は $q$ と互換性がありません。

ポセット $\{\mathbb{1}, a\}$ と $a < \mathbb{1}$ は分離的ではありません: $\mathbb{1} \not\le a$ ですが、各条件は $a$ と互換性があります。 $\omega$ と $\subseteq$ の無限サブセットのポセットも分離的ではありません。 $p = \omega$ と $q = \omega \setminus \{0\}$ を考えてみましょう。各無限セットは $q$ と互換性があります。
:::

## 通常のオープンセット

特定のポーズセットの代数はトポロジーから得られます。 $\mathbb{R}$ の開集合 $U = (0, 1) \cup (1, 2)$ を見てください。ポイント 1 が欠落しています (@fig:fpos-regular-open)。 $U$ のクロージャーの内部が隙間を埋めます: $\operatorname{int} \overline{U} = \operatorname{int} [0, 2] = (0, 2)$。

::: figure fig:fpos-regular-open {fig=f9-fpos-regular-open width=0.85}
上: オープン セット $U = (0, 1) \cup (1, 2)$。中央: $[0, 2]$ の閉鎖。下: クロージャの内部 $(0, 2)$。そのため、$U$は通常営業ではありません。
:::

::: definition def:fpos-regular-open (レギュラーオープンセット)
$X$ を位相空間とする。オープン セット $U \subseteq X$ は、$U = \operatorname{int} \overline{U}$ の場合は **通常のオープン セット**です。包含順に並べた、$X$ のすべての通常のオープン セットのセットを $\operatorname{RO}(X)$ と書きます。
:::

開集合 $U$ の場合は、$\neg U = \operatorname{int}(X \setminus U)$ とします。 $U$と共通点のない最大のオープンセットです。したがって、オープンセット $U$ および $V$ の場合、$V \subseteq \neg U$ の場合に限り、$U \cap V = \emptyset$ が存在します。

::: lemma lem:fpos-regular-open (オープンセットのルール)
$U$ と $V$ を $X$ の開集合とします。

1. $U \subseteq V$の場合は$\neg V \subseteq \neg U$。さらに$U \subseteq \neg \neg U$と$\neg \neg \neg U = \neg U$。
2. $\operatorname{int} \overline{U} = \neg \neg U$。したがって、$U$ は $U = \neg \neg U$ の場合にのみ通常オープンであり、各セット $\neg U$ は通常オープンです。
3. $\neg \neg (U \cap V) = \neg \neg U \cap \neg \neg V$。
:::

::: proof
*パート 1.* $U \subseteq V$ の場合、$\neg V$ は $U$ と共通点がないため、$\neg V \subseteq \neg U$ になります。セット $\neg U$ と $U$ には共通点がないため、$U \subseteq \neg \neg U$ になります。これを $\neg U$ に適用すると、$\neg U \subseteq \neg \neg \neg U$ が得られます。もう 1 つのインクルードは、最初のステートメントによる $U \subseteq \neg \neg U$ からのものです。

*パート 2.* $\operatorname{int}(X \setminus U)$ の補数は $\overline{U}$ です。つまり、$\neg \neg U = \operatorname{int}(X \setminus \neg U) = \operatorname{int} \overline{U}$。セット $\neg U$ はパート 1 によって通常公開されます。

*パート 3.* インクルージョン $\subseteq$ はパート 1 から続きます。もう 1 つは $N = \neg (U \cap V)$ とします。 $N$ には $\neg \neg U \cap \neg \neg V$ との共通点がないことがわかります。 $N \cap U \cap V = \emptyset$ があるので、$N \cap U \subseteq \neg V$ になります。したがって、$N \cap U \cap \neg \neg V = \emptyset$、したがって、$N \cap \neg \neg V \subseteq \neg U$。したがって、$N \cap \neg \neg V \cap \neg \neg U = \emptyset$。
:::

::: proposition prop:fpos-regular-open-algebra (正則開集合の代数)
$X$ を空ではない位相空間とする。したがって、$\operatorname{RO}(X)$ は完全なブール代数になります。その操作は、
$$ U \wedge V = U \cap V, \qquad U \vee V = \neg \neg (U \cup V), \qquad \bigvee S = \neg \neg \bigcup S, \qquad \bigwedge S = \operatorname{int} \bigcap S , $$
$U$ の補数は $\neg U$、$0 = \emptyset$、$1 = X$ です。
:::

::: proof
*参加します* $S \subseteq \operatorname{RO}(X)$ にしましょう。セット $\neg \neg \bigcup S$ は通常開いており、各 $U \in S$ が含まれています。通常のオープン セット $W$ に各 $U \in S$ が含まれる場合、次に $\bigcup S \subseteq W$、そして $\neg \neg \bigcup S \subseteq \neg \neg W = W$ が含まれます。したがって、それは最小の上限です。

*会いましょう* $W = \operatorname{int} \bigcap S$ しましょう。 $U \in S$ には $\neg \neg W \subseteq \neg \neg U = U$ があります。したがって、$\neg \neg W$ は、$\bigcap S$ および $\neg \neg W \subseteq W$ のオープンサブセットです。ということで$W$は通常営業です。すべての $U \in S$ に含まれる各オープン セットが含まれます。 2セットの場合、$U \cap V$はすでにオープンしています。

*補足* $U \cap \neg U = \emptyset$。セット $\neg (U \cup \neg U)$ には、$U$ との共通点はなく、$\neg U$ との共通点もありません。したがって、これは $\neg U \cap \neg \neg U = \emptyset$ および $U \vee \neg U = \neg \emptyset = X$ のサブセットです。

*分配法則* 補題のパート 3 により、
$$ U \wedge (V \vee W) = \neg \neg U \cap \neg \neg (V \cup W) = \neg \neg \bigl( (U \cap V) \cup (U \cap W) \bigr) = (U \wedge V) \vee (U \wedge W) . $$
もう 1 つの法則は、この法則に従います: $(U \vee V) \wedge (U \vee W) = \bigl( (U \vee V) \wedge U \bigr) \vee \bigl( (U \vee V) \wedge W \bigr) = U \vee (U \wedge W) \vee (V \wedge W) = U \vee (V \wedge W)$。
:::

## 定理

ここで、$\mathbb{P}$ を強制法ポーズセットにします。 @def:fpos-dense でオープンと呼ばれた、下向きに閉じられたセットは、$\mathbb{P}$ 上のトポロジのオープン セットです。そのようなセットの和集合と交差は、再び下向きに閉じられます。今後、$\mathbb{P}$ はこのトポロジーを継承し、$\operatorname{RO}(\mathbb{P})$ はその通常の開集合の代数になります。オープン $U$ の場合、セット $\neg U$ および $\neg \neg U$ は次のとおりです。
$$ \neg U = \{q : q \perp u \text{ for all } u \in U\}, \qquad \neg \neg U = \{q : U \text{ is dense below } q\} . $$
実際、$q \in \neg U$ は、$q$ を含む最小の開集合 $\mathord{\downarrow} q = \{r : r \le q\}$ が $U$ との共通要素を持たない場合に限ります。したがって、各 $r \le q$ が一部の $u \in U$ と互換性がある場合に限り、$q \in \neg \neg U$ になります。 $U$ はオープンなので、各 $r \le q$ には $U$ の拡張子があることがわかります。私たちは定義します
$$ e(p) = \operatorname{int} \overline{\mathord{\downarrow} p} = \neg \neg \mathord{\downarrow} p = \{q : \text{each } r \le q \text{ is compatible with } p\} . $$

::: theorem thm:fpos-completion (ポセットの完成)
$\mathbb{P}$ を強制法ポーズセットとし、$B = \operatorname{RO}(\mathbb{P})$ とします。

1. $B$ は完全なブール代数であり、マップ $e: \mathbb{P} \to B^+$ はすべての $p, q \in \mathbb{P}$ に対して次のプロパティを持ちます。
- $p \le q$ の場合は $e(p) \le e(q)$;
- $p \perp q$ の場合は $e(p) \wedge e(q) = 0$;
- 各 $b \in B^+$ には、$e(r) \le b$ を含む $r \in \mathbb{P}$ があります。
2. $e(p) \le e(q)$ は、$p$ の各拡張機能が $q$ と互換性がある場合に限ります。 $\mathbb{P}$ が分離型の場合、$p \le q$ の場合に限り、$e(p) \le e(q)$ になります。
3. $C$ を完全なブール代数とし、$f: \mathbb{P} \to C^+$ にパート 1 の 3 つのプロパティを持たせます。すると、すべての $p \in \mathbb{P}$ に対して、$h(e(p)) = f(p)$ との同型 $h: B \to C$ が 1 つだけ存在します。
:::

ペア $(B, e)$ は、$\mathbb{P}$ の **ブール補完**です。パート 3 では、一意の同型写像まで一意であると述べています。パート 3 の証明は長いです。最初に読んだときは、パート 2 の後で停止できます。

::: proof
*パート 1.* $B$ は、@prop:fpos-regular-open-algebra による完全なブール代数です。 $p \in e(p)$ なので、セット $e(p)$ は空ではありません。最初のプロパティは、$e$ の定義と @lem:fpos-regular-open のパート 1 に従います。 $p \perp q$ の場合は $\mathord{\downarrow} p \cap \mathord{\downarrow} q = \emptyset$、つまり補題のパート 3 により $e(p) \cap e(q) = \neg \neg \emptyset = \emptyset$ になります。 3 番目のプロパティには、$r \in b$ を選択します。次に$\mathord{\downarrow} r \subseteq b$、$e(r) \subseteq \neg \neg b = b$。

*パート 2.* $e(p) \subseteq e(q)$ の場合は、$p \in e(q)$。 $p \in e(q)$ の場合は、$\mathord{\downarrow} p \subseteq e(q)$ および $e(p) \subseteq \neg \neg e(q) = e(q)$。したがって、$e(p) \le e(q)$ は $p \in e(q)$ と同じであり、これは $p$ の拡張に関するステートメントです。 $\mathbb{P}$ と $p \not\le q$ が分離されている場合、一部の $r \le p$ は $q$ と互換性がないため、$e(p) \not\le e(q)$ になります。

*パート 3.* 3 つのプロパティのみを使用するため、以下のすべての事実が $(B, e)$ と $(C, f)$ に当てはまります。 $f$ について記載します。

(a) *$p \perp q$ $f(p) \wedge f(q) = 0$ の場合およびその場合に限ります。* 一方向が 2 番目のプロパティです。 $r \le p$ と $r \le q$ の場合は、$0 \ne f(r) \le f(p) \wedge f(q)$。

(b) *$p$ の各拡張が $q$ と互換性がある場合に限り、*$f(p) \le f(q)$。* $r \le p$ と $r \perp q$ の場合は、$f(r) \le f(p)$ と $f(r) \wedge f(q) = 0$、つまり $f(p) \not\le f(q)$。 $f(p) \not\le f(q)$ の場合、一部の $r$ については $f(r) \le f(p) \wedge \neg f(q)$。 (a) により、$f(s) \wedge f(q) = 0$ 以降、$r$ と $p$ は共通の拡張子 $s$ と $s \perp q$ を持ちます。

(c) *各 $c \in C$ は、すべての $f(p)$ と $f(p) \le c$ の結合です。* $d$ をこの結合とします。続いて$d \le c$。 $d \ne c$ の場合は $c \wedge \neg d \ne 0$、つまり $p$ の場合は $f(p) \le c \wedge \neg d$ になります。次に、$d$ の定義による $f(p) \le d$、および $f(p) \le \neg d$。つまり、$f(p) = 0$、矛盾しています。

ここで定義します
$$ h(b) = \bigvee \{f(p) : e(p) \le b\} \text{ for } b \in B, \qquad k(c) = \bigvee \{e(p) : f(p) \le c\} \text{ for } c \in C . $$

(d) *$e(q) \le b$ の場合に限り、*$f(q) \le h(b)$。* $e(q) \le b$ の場合、$f(q)$ は結合の要素の 1 つです。では、$e(q) \not\le b$ にしましょう。次に、一部の $r$ に対して $e(r) \le e(q) \wedge \neg b$、そして (a) によって、$r$ と $q$ の共通拡張子 $s$ が存在します。ということで$e(s) \le \neg b$。 $e(p) \le b$の場合は$e(s) \wedge e(p) = 0$、つまり$s \perp p$と$f(s) \wedge f(p) = 0$になります。無限結合の法則により、$f(s) \wedge h(b) = 0$。 $0 \ne f(s) \le f(q)$ なので、$f(q) \not\le h(b)$ になります。

(d)と(c)により、$k(h(b)) = \bigvee \{e(q) : e(q) \le b\} = b$。 $e$と$f$の役割は交換できるので、$h(k(c)) = c$。どちらのマップも $\le$ の順序を維持します。したがって、$h$ は順序の同型写像であり、順序が演算を固定するためブール代数の同型写像です。

*条件 $h(e(p)) = f(p)$。* (d) により、$e(q) \le e(p)$ の場合に限り、$f(q) \le h(e(p))$ になります。 (b) $q$ と $p$ についてはどちらも同じことを言っているため、これは $f(q) \le f(p)$ の場合にのみ当てはまります。したがって、要素 $h(e(p))$ と $f(p)$ はその下に同じ $f(q)$ を持ち、(c) によりそれらは等しくなります。

*一意性* $h'$ と $h' \circ e = f$ の同型により、すべての結合が維持されます。つまり (c) による $h'(b) = h' \bigl( \bigvee \{e(p) : e(p) \le b\} \bigr) = \bigvee \{f(p) : e(p) \le b\} = h(b)$ です。
:::

::: example ex:fpos-completions (3つの完了)
*9 つの条件。* このセクションの冒頭にある $\operatorname{Fn}(2, 2)$ から $\{00, 01, 10, 11\}$ のサブセットへのマップには 3 つのプロパティがあります。したがって、$\operatorname{Fn}(2, 2)$ の完成は、4 つの原子と 16 個の要素を含む代数です。

*チェーン。* $\{\mathbb{1}, a\}$ と $a < \mathbb{1}$ を組み合わせると、$e(\mathbb{1}) = e(a) = \{\mathbb{1}, a\}$ が得られます。補完には 2 つの要素 0 と 1 があります。マップ $e$ は 1 対 1 ではありません。

*有限バイナリ条件。* $\operatorname{Fn}(\omega, 2)$ の場合は、@def:tych-cantor-cube および $f(p) = \{x \in 2^\omega : p \subseteq x\}$ のトポロジを持つ $C = \operatorname{RO}(2^\omega)$ を使用します。これらのセットはオープンおよびクローズであるため、定期的にオープンしており、トポロジの基礎を形成します。 3 つのプロパティが成り立つので、$\operatorname{RO}(\operatorname{Fn}(\omega, 2)) \cong \operatorname{RO}(2^\omega)$ となります。
:::

::: pitfall
$\mathbb{P} \in M$ の場合、$M$ は独自の補完 $B = \operatorname{RO}(\mathbb{P})^M$ を構築できます。 $M$ では、$B$ の各サブセットに結合があります。 $\mathbf{V}$ から見ると、代数 $B$ は可算であり、$M$ にない集合 $S \subseteq B$ には結合が必要ありません。 「密」は絶対的ですが、「完全」は絶対ではありません。
:::

$\operatorname{RO}(\mathbb{P})$ の要素は真理値として機能します。$p$ は、$e(p) \le b$ の場合に $b$ が真であると判断します。スコットとソロベイはこのアイデアを強制法的に構築しました。

::: check chk:fpos-completion
1. $(0, 1) \cup (2, 3)$、$\mathbb{R} \setminus \{0\}$、$(0, 1) \cup (1, 2) \cup (3, 4)$ のセットのうち、$\mathbb{R}$ で通常オープンなのはどれですか?それ以外の場合は、$\neg \neg U$ と入力します。
2. $a \perp b$ でポーズセット $\{\mathbb{1}, a, b\}$ を完成させます。要素はいくつありますか?
3. $\operatorname{RO}(\mathbb{P})$ の $\bigvee \{e(d) : d \in D\} = 1$ である場合に限り、$D \subseteq \mathbb{P}$ が優先されることを示します。
4. $\omega$ と $\subseteq$ の無限サブセットのポーズで、$a \setminus b$ が有限である場合に限り、$e(a) \le e(b)$ であることを示します。
:::
