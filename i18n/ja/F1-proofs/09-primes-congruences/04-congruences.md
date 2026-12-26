---
title: 合同
---

今日は火曜日です。 100日後は何曜日ですか?カレンダーは必要ありません。 7 日ごとに火曜日と $100 = 14 \cdot 7 + 2$ が戻るので、100 日後には火曜日の 2 日後の木曜日になります。 100 を 7 で割った余りだけが問題となります。第 6 章では、このアイデアに $n$ を法とする合同という名前を付け、それが同値関係 (@ex:rel-congruence) であることを示しました。このセクションでは、それを計算用のツールに変えます。

## 合同と剰余

::: definition def:congruence (合同法n)
$n \geq 1$ にしましょう。 2 つの整数 $a$ と $b$ は、$n \mid a - b$ の場合、$n$ を法として**合同**されます。 $a \equiv b \pmod{n}$と書きます。
:::

つまり、$100 \equiv 2 \pmod{7}$、$100 - 2 = 98 = 7 \cdot 14$以降です。 $-1 \equiv 6 \pmod{7}$、$10 \equiv 1 \pmod{9}$も。すべての整数は、他のすべてのモジュロ 1 と合同です。2 つの数値は、両方とも偶数であるか、両方とも奇数の場合、モジュロ 2 で合同です。次の命題では、合同は「同じ剰余」と同じであると述べています。これは、曜日に使用した形式です。

::: proposition prop:pc-same-remainder (合同とは同じ余りを意味する)
$n \geq 1$ にしましょう。次に、$a \bmod n = b \bmod n$ の場合に限り、$a \equiv b \pmod{n}$ になります。特に、各整数は、$0, 1, \dots, n - 1$ の 1 つ、つまりその剰余に一致します。
:::

::: proof
$a = qn + r$ と $b = q'n + r'$ を $0 \leq r, r' < n$ (@thm:division-algorithm) と書きます。続いて$a - b = (q - q')n + (r - r')$。 $r = r'$の場合は$n \mid a - b$。逆に、$n \mid a - b$の場合は$n \mid r - r'$となります。ただし、$-n < r - r' < n$、およびこの範囲内の $n$ の倍数は 0 だけなので、$r = r'$ になります。
:::

::: lean prop:pc-same-remainder
:::

::: definition def:residue-class (残基クラス)
$n \geq 1$ にしましょう。整数 $a$ モジュロ $n$ の **剰余クラス** は集合です
$$ [a] = \{ b \in \mathbb{Z} : b \equiv a \pmod{n} \} = \{ \dots, a - 2n, a - n, a, a + n, a + 2n, \dots \} . $$
:::

留数クラスは、合同法 $n$ (@def:equivalence-class) の同値クラスです。 @prop:pc-same-remainder によって、それらのうちの $n$、$[0], [1], \dots, [n - 1]$ が正確に存在し、それらは @ex:rel-integers-mod-n のセット $\mathbb{Z}_n$ を形成します。モジュロ 7 クラス $[2]$ は $\{\dots, -12, -5, 2, 9, 16, \dots\}$ です。つまり、0 日目が火曜日の場合に木曜日に当たるすべての日です。

## 合同式を使った算術

数値を和、積、べき乗の一致する数値に置き換えることができます。第 6 章では、和と積 (@ex:rel-addition-mod-n) についてこれを確認しました。パワーを追加したものがこちらです。

::: proposition prop:pc-congruence-arithmetic (合同の法則)
$a \equiv a' \pmod{n}$ と $b \equiv b' \pmod{n}$ とします。それから

1. $a + b \equiv a' + b' \pmod{n}$;
2. $ab \equiv a'b' \pmod{n}$;
3. $k \in \mathbb{N}$ごとに$a^k \equiv a'^k \pmod{n}$。
:::

::: proof
$a - a' = ns$ および $b - b' = nt$ と書きます。

1. $(a + b) - (a' + b') = n(s + t)$。
2. $ab - a'b' = a(b - b') + (a - a')b' = n(at + sb')$。
3. $k$ の誘導により。 $k = 0$ の場合、両側は 1 です。$a^k \equiv a'^k$ の場合、パート 2 をこの合同式と $a \equiv a'$ に適用すると、$a^{k+1} \equiv a'^{k+1}$ が得られます。
:::

これらのルールを使用すると、各ステップで削減し、数値を小さく保つことができます。

::: example ex:pc-last-digit (最後の数字)
$7^{100}$ の最後の桁は何ですか?最後の桁は 10 を法とした余りです。 10 を法とした 7 の累乗を計算します: $7^1 \equiv 7$、$7^2 = 49 \equiv 9$、$7^3 \equiv 9 \cdot 7 = 63 \equiv 3$、および $7^4 \equiv 3 \cdot 7 = 21 \equiv 1$。つまり、$7^{100} = (7^4)^{25} \equiv 1^{25} = 1 \pmod{10}$、最後の桁は 1 です。$7^{100}$ という数字は 85 桁ありますが、これを書き留めたことはありません。
:::

::: example ex:pc-powers-of-three (3 の累乗の剰余 7)
3 のモジュロ 7 のべき乗は $1, 3, 2, 6, 4, 5$、次に $3^6 \equiv 1$ なので、これが繰り返されます。 @fig:clock-mod-7 は、7 時間の時計でそれらを描画します。 $100 = 16 \cdot 6 + 4$ なので、$3^{100} = (3^6)^{16} \cdot 3^4 \equiv 3^4 \equiv 4 \pmod{7}$ になります。
:::

::: figure fig:clock-mod-7 {fig=f1-clock-mod-7 width=0.45}
時計の 7 を法とする整数。矢印は、1、3、2、6、4、5 の累乗 $3^0, 3^1, \dots, 3^5$ を結合します。次のステップでは、$3^6 \equiv 1 \pmod{7}$ なので、ウォークは 1 に戻ります。ゼロ以外の時間はすべて散歩中です。
:::

::: example ex:pc-casting-out-nines (9のテスト)
$10 \equiv 1 \pmod{9}$ 以降、$k$ ごとに $10^k \equiv 1 \pmod{9}$ も追加されます。したがって、10 進数の数値 $d_k \dots d_0$ (@def:base-representation) は次の条件を満たします。
$$ d_k 10^k + \dots + d_1 10 + d_0 \equiv d_k + \dots + d_1 + d_0 \pmod{9} . $$
数値は、9 を法とする数字の合計に一致します。たとえば、$2026 \equiv 2 + 0 + 2 + 6 = 10 \equiv 1 \pmod{9}$、実際には $2026 = 9 \cdot 225 + 1$ です。特に、$9 \mid n$ は、$n$ の桁の合計を 9 で割ったときと同じになります。
:::

::: pitfall pit:pc-no-division
合同式は加算および乗算できますが、除算はできません。 $2 \cdot 3 \equiv 2 \cdot 0 \pmod{6}$からは2:$3 \not\equiv 0 \pmod{6}$をキャンセルすることはできません。 @sec:fermat-euler は、$n$ と互いに素である因数をキャンセルできることを示します。指数は、$n$ を法として減らすことはできません: $2^{10} = 1024 \equiv 2 \pmod{7}$、$2^{3} = 8 \equiv 1 \pmod{7}$、$10 \equiv 3 \pmod{7}$。 @sec:fermat-euler が説明しているように、7 を法とする指数は 6 を法として換算されます。
:::

::: check chk:pc-congruences
1. $39 \equiv 4 \pmod{7}$、$-3 \equiv 11 \pmod{7}$、$100 \equiv 1 \pmod{11}$ のうちどれが当てはまりますか?
2. $2^{20}$ を 7 で割った余りを求めます。
3. $3^{2026}$ の最後の桁を見つけます。
4. 各整数 $n$ について、$n^2 \equiv 0$ または $n^2 \equiv 1 \pmod{4}$ であることを証明します。
:::
