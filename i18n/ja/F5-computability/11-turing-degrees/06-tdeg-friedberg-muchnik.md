---
title: 優先方法
---

Kleene と Post のセットには、各ステップで $\emptyset'$ が必要です。 $A$ と $B$ c.e. を作成するには、構築は各段階でこれまでに計算した内容を決定する必要があり、数値を再度取り出すことはできません。 Friedberg [@friedberg1957] と Muchnik [@muchnik1956] は、これを行う方法を独自に発見しました。

::: theorem thm:tdeg-friedberg-muchnik (Friedberg and Muchnik) {lean="none: the proof uses the priority method, and it is long"}
c.eがあります。 $A$ と $B$ を $A \not\le_T B$ と $B \not\le_T A$ で設定します。つまり、$\mathbf{0} < \deg(A) < \mathbf{0}'$、これがポストの問題の答えになります。
:::

::: definition def:tdeg-requirement (Requirements and priority) {lean="none: this library has no constructions by the priority method yet"}
*要件*は、$e \in \mathbb{N}$ の場合、$R_{2e}$: $\chi_A \ne \varphi^B_e$、および $R_{2e + 1}$: $\chi_B \ne \varphi^A_e$ です。 $i < j$ の場合、$R_i$ は $R_j$ より *優先度が高くなります*。以下の構造では、$R_i$ は、$\chi \ne \varphi$ を作成しようとする番号である *証人* $x_i$ を保持しています。 $R_i$ が動作すると、*拘束* $r_i$、その実行の使用を記録します。要件は、その証人を失うと *初期化* されます。動作後に初期化されると＊傷つきます＊。
:::

**優先方式** とは、要件間の矛盾を優先順位によって解決する仕組みです。 @fig:tdeg-requirements には最初の要件がリストされています。

::: figure fig:tdeg-requirements {fig=f5-tdeg-requirements width=0.95}
最初の 8 つの要件 (左から右の優先順位)。それぞれが一方のセットを自分の神託として読み取り、もう一方のセットに自分の証人を入れることができます。 $R_i$ は、その右側の要件のみを損なう可能性があります。
:::

$\varphi^{Y}_e(x)[s]$ は、オラクル $Y$ を使用した、最大 $s$ ステップの $x$ 上のオラクル プログラム $e$ の実行を表すものとします。 $i = 2e$ の場合でも、$R_i$ の *独自の* セットは $A$ で、そのオラクル セットは $B$ です。奇数の $i = 2e + 1$ の場合は、$B$ および $A$ です。数値が少なくとも $1$ であり、これまでに使用されたすべての数値 (すべての目撃者、$A$ または $B$ のすべてのメンバー、およびすべての拘束) よりも大きい場合、その数値はその段階で *新鮮* です。

::: algorithm alg:tdeg-friedberg-muchnik (フリードベルク・ムシュニク建設)
開始時は $A_0 = B_0 = \emptyset$ であり、証人がいる要件はありません。 $s = 1, 2, \dots$ ステージで:

1. $i < s$ を持ち、証人がいない各 $R_i$ は、新しい証人を取得します。
2. $R_i$ は、$i < s$、$R_i$ が証人 $x_i$ を取得して以来動作していない場合、および $\varphi^{Y}_e(x_i)[s]$ が出力 $0$ で停止する場合、*注意が必要*です。ここで、$e = \lfloor i / 2 \rfloor$ および $Y$ は、この段階での $R_i$ のオラクル セットです。
3. 一部の $R_i$ に注意が必要な場合は、$i$ を最も注意が必要なものにします。 $x_i$ を $R_i$ の独自のセットに入れ、$r_i$ を実行の使用とし、すべての $R_j$ を $j > i$ で初期化します。

$A$ は $A_s$ の結合であり、$B$ は $B_s$ の結合です。
:::

```go file=examples/F5/priority/priority.go region=act
own, oracle := sets[i%2], sets[1-i%2]
r := hier.Run(opp[i/2], func(y int) bool { return oracle[y] }, s, wit[i])
if !r.Halted || r.Out != 0 {
    continue // R_i does not require attention
}
own[wit[i]] = true // now χ(x) = 1 ≠ 0 = φ(x) for x = wit[i]
ev := Event{Stage: s, Req: i, X: wit[i], Use: Use(r)}
fresh = max(fresh, ev.Use) // later witnesses lie above the use
// initialize the lower requirements
for j := i + 1; j < n; j++ {
    if run.Acted[j] {
        ev.Injured = append(ev.Injured, j) // R_j is injured
    }
    wit[j], run.Acted[j] = 0, false
}
```

$R_i$ のアクションにより、計算 $\varphi^Y_e(x_i) = 0$ が維持されます。これより低い要件のその後の証人はすべて新しいため、それらは $r_i$ より上にあり、より高い要件だけが $r_i$ より下の数値を $Y$ に入れることができます。 $A$ または $B$ に入力された番号は、その要件が損なわれた場合でも、そこに残ります。各要件が有限にのみ傷害される優先構造では、**有限傷害**がよく使用されます。次の結果は、これがそうであることを示しています。

::: proposition prop:tdeg-finite-injury (Finite injury) {lean="none: this library has no constructions by the priority method yet"}
$i$ ごとに、$R_i$ は有限段階でのみ動作し、有限段階でのみ初期化されて満たされます。
:::

::: proof
$i$ の帰納法により、すべての $i$ について次のように示されます。$R_i$ は有限の段階でのみ動作します。 $i \ge 0$ とし、これがすべての $j < i$ に当てはまると仮定します。 $i = 0$ の場合、そのような $j$ はありません。 $s_0 > i$ のステージに上がり、その後 $j < i$ を持つ $R_j$ は行動しません。 $R_i$ は、$j < i$ を備えた一部の $R_j$ が動作した場合のみ初期化されるため、$s_0$ 以降は初期化されません。したがって、ステージ $s_0 + 1$ から 1 人の証人 $x$ を保持し、最大で 1 回だけ行動し、有限の頻度で行動します。有限の初期化も頻繁に行われます。

次に、$i = 2e$、最終証人 $x$ とします。奇妙なケースも同じです。 $x$ が最終的なため、$R_i$ が $x$ を取得した後は、$j < i$ を持つ $R_j$ は動作しません。証人は新しいため、各番号は 1 つの要件のみの証人です。

*ケース 1: $R_i$ は、$r$ を使用して、ステージ $s_1$ で $x$* と動作します。次に$x \in A$、$\varphi^{B_{s_1}}_e(x) = 0$。 $s_1$ の後に、$B$ に入力される数値は、$s_1$ の後に選択された $j > i$ を伴う要件 $R_j$ の証人であるため、新鮮であり、$r$ よりも大きくなります。したがって、$B$ と $B_{s_1}$ は $r$ の下で一致し、$\varphi^B_e(x) = 0 \ne 1 = \chi_A(x)$ は @prop:ahier-use で一致します。

*ケース 2: $R_i$ は $x$ と一緒に動作することはありません。* 次に、$x \notin A$、つまり $\chi_A(x) = 0$。 $\varphi^B_e(x) = 0$ だとします。その実行では有限の多くの質問があり、$B_s$ はすべての大きな $s$ についてそれらの質問について $B$ に同意します。したがって、すべての大きな $s$ では、$\varphi^{B_s}_e(x)[s]$ は出力 $0$ で停止し、$R_i$ には注意が必要です。大きい $s$ の場合、$R_j$ と $j < i$ は注意が必要です。それ以外の場合、注意が必要な最小要件は、$s$ で動作する唯一の要件であり、$k < i$ を備えた $R_k$ になります。したがって、$R_i$ は $x$ と連動し、矛盾します。したがって、$\varphi^B_e(x)$ は未定義であるか、$0$ ではなく、どちらの場合も $\varphi^B_e(x) \ne \chi_A(x)$ です。
:::

::: proof (@thm:tdeg-friedberg-muchnik の証明)
すべての実行は $s$ ステップの後に停止するため、各ステージは有限の計算です。したがって、$A$ と $B$ は c.e. です。 @prop:tdeg-finite-injury までにすべての要件が満たされるため、$e$ ごとに $\chi_A \ne \varphi^B_e$ および $\chi_B \ne \varphi^A_e$ になります。したがって、$A \not\le_T B$ と $B \not\le_T A$ です。 $A$ が決定可能であれば、$A \le_T B$ になります。 $K \le_T A$ の場合、$B$ は c.e. であるため、$B \le_T K \le_T A$ になります。どちらも false なので、$\mathbf{0} < \deg(A) < \mathbf{0}'$ になります。
:::

## ランニング

`FriedbergMuchnik` は、$\varphi_0, \dots, \varphi_3$ の代わりに `Opponents` の 4 つのプログラムを使用して構築を実行するため、要件は $R_0, \dots, R_7$ になります。 @fig:tdeg-run は $12$ のステージを示し、@fig:tdeg-injury は各目撃者の人生を示します。

- ステージ $1$ および $2$: $R_0$ は証人 $1$ を取得し、$R_1$ は新鮮な番号が少なくとも $1$ であるため、最も新鮮でない番号 $2$ を取得します。 `Wait` は空のオラクルのメンバーを見つけられず、停止しません。
- $3$ および $4$ ステージ: `Zero` がすぐに停止するため、$R_2$ はその証人 $3$ を $A$ に配置し、$R_3$ は $4$ を $B$ に配置し、$0$ を使用します。
- ステージ $5$: $2$ 上の `Wait` とオラクル $A = \{ 3 \}$ は、$2$ と $3$ について尋ねて停止します。 $R_1$は$4$を拘束した状態で$2$を$B$に押し込み、$R_2$と$R_3$を傷つけます。番号 $3$ および $4$ は、$A$ および $B$ に残ります。
- ステージ $6$: $B = \{ 2, 4 \}$ を使用した $1$ 上の `Wait` は、$3$ を使用して停止します。 $R_0$ は、$1$ を $A$ の拘束 $4$ より下に置き、$R_1$ を負傷させます。
- $7$から$10$へのステージ: $R_2$は証人$11$と行動し、$R_1$は$10$と行動し、再び$R_2$を傷つける$12$を使用し、次に$R_2$と$21$、および$R_3$と$27$を使用します。

`NextIn` は数値 $y \ge x \ge 1$ を出力しますが、$0$ は出力しないため、$R_4$ と $R_5$ は動作しません。彼らはセットの外で目撃者と面会する。 `Loop` は停止しないため、$R_6$ と $R_7$ も動作しません。最後は$A = \{ 1, 3, 11, 21 \}$と$B = \{ 2, 4, 10, 27 \}$。 $R_1$ は 1 回、$R_2$ は 2 回、$R_3$ は 1 回負傷しています。

::: figure fig:tdeg-run {fig=f5-tdeg-run width=1.0}
$12$ ステージでの `FriedbergMuchnik` 対 `Opponents` の実行。各行はアクションを含むステージです。つまり、動作する要件、$A$ または $B$ に入力される数値、およびその実行の使用です。最後の列には、それが害する要件がリストされています。
:::

::: figure fig:tdeg-injury {fig=f5-tdeg-injury width=1.0}
同じ実行をタイムラインとして実行し、$R_0, \dots, R_3$ ごとに行を表示します。バーは証人が拘束されている時間を示し、点は行為を示し、バツは負傷を示します。 $R_2$ が最後に保持する証人は 4 番目の証人です。
:::

::: check chk:tdeg-friedberg-muchnik
1. $6$ 段階では、$2$ 上で `Wait` を実行すると、新しい $A = \{ 1, 3 \}$ を使用した $0$ が得られます。 $R_1$ がすべて同じように初期化されるのはなぜですか?
2. なぜ $R_i$ の証人は新鮮でなければならず、$A$ 以外の番号はだめなのでしょうか?
3. 決して害を及ぼさない要件はどれですか?
:::
